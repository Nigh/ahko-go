package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func put(t *testing.T, root, name string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
}

func TestScanKeysIconsAndPNGCap(t *testing.T) {
	root := filepath.Join(t.TempDir(), "目录 with spaces")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"[1]Alpha.exe", "[1]Beta.exe", "[8]Invalid.exe", "plain.exe", "alpha.PNG"} {
		put(t, root, name)
	}
	for i := range 20 {
		put(t, root, "icon"+string(rune('A'+i))+".png")
	}
	items, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 4 {
		t.Fatalf("got %d targets", len(items))
	}
	if items[0].Name != "Alpha.exe" || items[0].Key != "1" || items[0].Icon != filepath.Join(root, "alpha.PNG") {
		t.Fatalf("first item: %+v", items[0])
	}
	if items[1].Name != "Beta.exe" || items[1].Key != "2" {
		t.Fatalf("duplicate key allocation: %+v", items[1])
	}
	if items[2].Name != "[8]Invalid.exe" || items[2].Key != "3" {
		t.Fatalf("invalid prefix handling: %+v", items[2])
	}
	if items[3].Key != "q" {
		t.Fatalf("default key order: %+v", items[3])
	}
}

func TestScanPrivilegePrefixes(t *testing.T) {
	root := t.TempDir()
	put(t, root, "[+Q]Admin.lnk")
	put(t, root, "Admin.png")
	put(t, root, "[q-]Standard.exe")
	put(t, root, "[+]Auto.exe")
	put(t, root, "Tools/[-]Child.lnk")
	put(t, root, "Tools/[1+]Child2.lnk")
	items, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 4 || len(items[3].Children) != 2 {
		t.Fatalf("unexpected pages: %+v", items)
	}
	if got := items[0]; got.Name != "Auto.exe" || got.Key != "1" || got.Privilege != Admin {
		t.Fatalf("automatic: %+v", got)
	}
	if got := items[1]; got.Name != "Admin.lnk" || got.Path != filepath.Join(root, "[+Q]Admin.lnk") || got.Icon != filepath.Join(root, "Admin.png") || got.Key != "q" || got.Privilege != Admin {
		t.Fatalf("explicit: %+v", got)
	}
	if got := items[2]; got.Name != "Standard.exe" || got.Key != "2" || got.Privilege != Standard {
		t.Fatalf("duplicate: %+v", got)
	}
	children := items[3].Children
	if children[0].Privilege != Standard || children[0].Key != "2" || children[1].Privilege != Admin || children[1].Key != "1" {
		t.Fatalf("category: %+v", children)
	}
}

func TestScanCategoryPrivileges(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{
		"[q+]Tools/Plain.exe",
		"[q+]Tools/[w]Shortcut.lnk",
		"[q+]Tools/[-]Standard.exe",
		"[q+]Tools/Folder/inside.exe",
		"Other/Child.exe",
		"Root.exe",
	} {
		put(t, root, name)
	}
	items, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 || len(items[0].Children) != 4 || len(items[1].Children) != 1 {
		t.Fatalf("unexpected pages: %+v", items)
	}
	for _, child := range items[0].Children {
		want := Admin
		if child.Name == "Standard.exe" {
			want = Standard
		}
		if child.Privilege != want {
			t.Errorf("%q: privilege %v, want %v", child.Path, child.Privilege, want)
		}
	}
	if items[1].Children[0].Privilege != Standard || items[2].Privilege != Standard {
		t.Fatalf("admin privilege escaped category: %+v", items)
	}
}

func TestPrivilegeMarkers(t *testing.T) {
	for _, tc := range []struct {
		raw, name, key string
		privilege      Privilege
	}{
		{"[q]C++.exe", "C++.exe", "q", Standard},
		{"[-q]Tool.exe", "Tool.exe", "q", Standard},
		{"[1][+]Tool.exe", "Tool.exe", "1", Admin},
		{"[q+-]Tool.exe", "Tool.exe", "q", Standard},
		{"[-][q+]Tool.exe", "Tool.exe", "q", Standard},
		{"[+][q-]Tool.exe", "Tool.exe", "q", Standard},
		{"[+] Tool.exe", " Tool.exe", "", Admin},
		{"[+Tool.exe", "[+Tool.exe", "", Standard},
		{"[8]Tool.exe", "[8]Tool.exe", "", Standard},
		{"[8+]Tool.exe", "[8+]Tool.exe", "", Standard},
	} {
		got := newItem(entry{name: tc.raw}, Standard)
		if got.Name != tc.name || got.Key != tc.key || got.Privilege != tc.privilege {
			t.Errorf("%q: %+v", tc.raw, got)
		}
	}
}

func TestScanCategoryIconsAndEmptyFolders(t *testing.T) {
	root := t.TempDir()
	put(t, root, filepath.Join("Empty", "_icon.png"))
	put(t, root, filepath.Join("Tools", "_icon.png"))
	put(t, root, filepath.Join("Tools", "[Q]Child dir", "app.exe"))
	items, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Name != "Tools" || items[0].Icon != filepath.Join(root, "Tools", "_icon.png") {
		t.Fatalf("categories: %+v", items)
	}
	if len(items[0].Children) != 1 || items[0].Children[0].Name != "Child dir" || items[0].Children[0].Key != "q" || !items[0].Children[0].Directory {
		t.Fatalf("children: %+v", items[0].Children)
	}
	put(t, root, "Tools.png")
	items, err = Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if items[0].Icon != filepath.Join(root, "Tools.png") {
		t.Fatalf("matching root PNG must override _icon.png: %+v", items[0])
	}
}

func TestScanSkipsPNGAndEmptyCategoriesBeforeCapacity(t *testing.T) {
	root := t.TempDir()
	for i := range 20 {
		put(t, root, filepath.Join("Empty"+string(rune('A'+i)), "_icon.png"))
	}
	for i := range 20 {
		put(t, root, "Target"+string(rune('A'+i))+".exe")
		put(t, root, "Target"+string(rune('A'+i))+".png")
	}
	items, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != MaxItems || items[0].Name != "TargetA.exe" || items[15].Name != "TargetP.exe" {
		t.Fatalf("capacity and sorted order: count=%d first=%+v last=%+v", len(items), items[0], items[len(items)-1])
	}
	if items[0].Icon != filepath.Join(root, "TargetA.png") {
		t.Fatalf("custom icon path: %+v", items[0])
	}
}
func TestScanSecondLevelCapacityAndFoldersAreLeaves(t *testing.T) {
	root := t.TempDir()
	category := filepath.Join(root, "Category")
	if err := os.MkdirAll(category, 0755); err != nil {
		t.Fatal(err)
	}
	put(t, category, "Folder/inside.exe")
	for i := range 20 {
		put(t, category, "Target"+string(rune('A'+i))+".url")
	}

	items, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || len(items[0].Children) != MaxItems {
		t.Fatalf("category targets: %+v", items)
	}
	if got := items[0].Children[0]; got.Name != "Folder" || !got.Directory || len(got.Children) != 0 {
		t.Fatalf("nested folder must be launch target, got %+v", got)
	}
	if got := items[0].Children[MaxItems-1].Name; got != "TargetO.url" {
		t.Fatalf("sorted second-level cap ends at %q", got)
	}
}
