package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDefaults(t *testing.T) {
	c := Defaults()
	if c.Hotkey != "!q" || c.ShowAt != 10 || c.Fullscreen || c.AutoUpdate || c.AutoStart || c.AutoStartAdmin || c.Scale != 1 || c.Opacity != 86 {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestLoadOldINI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.ini")
	old := "[dir]\npath=C:\\watch\n[hotkey]\nkey=!q\nfullscreen=true\n[settings]\nshowat=17\n[update]\nver=1.2\nlast=2020-01-01\nautoupdate=false\nmirror=https://example.test\n"
	if err := os.WriteFile(path, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.WatchFolder != `C:\watch` || c.Hotkey != "!q" || !c.Fullscreen || c.ShowAt != 17 || c.AutoUpdate || c.Scale != 1 || c.Opacity != 86 || c.Theme != "simple" || c.Background != "" || c.Border != "" {
		t.Fatalf("old settings not loaded: %+v", c)
	}
	if c.Extra["update"]["ver"] != "1.2" || c.Extra["update"]["last"] != "2020-01-01" || c.Extra["update"]["mirror"] != "https://example.test" {
		t.Fatalf("legacy update data lost: %#v", c.Extra)
	}
}

func TestLoadINIKeysCaseInsensitively(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.ini")
	data := "[DIR]\nPATH=C:\\watch\n[HOTKEY]\nKEY=!q\nFULLSCREEN=1\n[SETTINGS]\nSHOWAT=10\n[UPDATE]\nAUTOUPDATE=0\nMIRROR=1\n[Custom]\nValue=preserved\n"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.WatchFolder != `C:\watch` || c.Hotkey != "!q" || !c.Fullscreen || c.ShowAt != 10 || c.AutoUpdate {
		t.Fatalf("case-insensitive fields not loaded: %+v", c)
	}
	if c.Extra["Custom"]["Value"] != "preserved" {
		t.Fatalf("unknown field not preserved: %#v", c.Extra)
	}
	if c.Extra["UPDATE"]["MIRROR"] != "1" {
		t.Fatalf("unknown legacy update key not preserved: %#v", c.Extra)
	}
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(saved), "[UPDATE]") || !strings.Contains(string(saved), "MIRROR=1") {
		t.Fatalf("case-variant update section was not merged safely: %s", saved)
	}
}

func TestExtraRoundTripAndAtomicReplace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.ini")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("old contents"), 0600); err != nil {
		t.Fatal(err)
	}
	c := Defaults()
	c.WatchFolder = "folder"
	c.AutoStart = true
	c.AutoStartAdmin = true
	c.Scale = 1.25
	c.Extra = map[string]map[string]string{
		"update": {"ver": "9.8", "last": "yesterday", "mirror": "mirror-url"},
		"custom": {"alpha": "one", "beta": "two"},
	}
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.WatchFolder != c.WatchFolder || !got.AutoStart || !got.AutoStartAdmin || got.Scale != c.Scale || !reflect.DeepEqual(got.Extra, c.Extra) {
		t.Fatalf("round trip mismatch: got %+v, want %+v", got, c)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "old contents") {
		t.Fatalf("existing file was not replaced: %q", data)
	}
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	repeated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(repeated) != string(data) {
		t.Fatalf("save order changed between writes:\nfirst:\n%s\nsecond:\n%s", data, repeated)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Fatalf("temporary file left behind: %v", entries)
	}
}

func TestLauncherAppearanceRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "setting.ini")
	c := Defaults()
	c.Extra["SETTINGS"] = map[string]string{"THEME": "invalid", "Background": "invalid", "Other": "keep"}
	for _, theme := range []string{"simple", "sakura", "neon", "cyberpunk", "ice", "starry", "blueprint", "magical", "tarot"} {
		for _, color := range []string{"#aB90fF", "#FF998880", ""} {
			c.Theme, c.Background, c.Border = theme, color, "#123aBC"
			if err := Save(path, c); err != nil {
				t.Fatal(err)
			}
			got, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if got.Theme != theme || got.Background != color || got.Border != c.Border || got.Extra["settings"]["Other"] != "keep" {
				t.Fatalf("theme %q, background %q: got %+v", theme, color, got)
			}
		}
	}
	c.Background = "#123456789"
	if err := Save(path, c); err == nil {
		t.Fatal("saved invalid background")
	}
	got, err := Load(path)
	if err != nil || got.Theme != "tarot" || got.Background != "" {
		t.Fatalf("invalid save replaced last valid settings: %+v, %v", got, err)
	}
}

func TestLegacyThemeColors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "setting.ini")
	for _, tc := range []struct{ ini, background, border string }{
		{"theme=dark", "", ""},
		{"theme=light", "#F7F9FD", "#7789A6"},
		{"background=#112233\ntheme=ocean", "#112233", "#4DC9F5"},
		{"theme=forest\nbackground=#445566", "#445566", "#79D19F"},
	} {
		if err := os.WriteFile(path, []byte("[settings]\n"+tc.ini), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := Load(path)
		if err != nil || got.Theme != "simple" || got.Background != tc.background || got.Border != tc.border {
			t.Fatalf("%s: %+v, %v", tc.ini, got, err)
		}
	}
}

func TestLoadRejectsMalformedConfig(t *testing.T) {
	for name, contents := range map[string]string{
		"missing separator": "not an ini entry\n",
		"invalid boolean":   "[hotkey]\nfullscreen=maybe\n",
		"nonfinite scale":   "[settings]\nscale=NaN\n",
		"large scale":       "[settings]\nscale=5\n",
		"large opacity":     "[settings]\nopacity=101\n",
		"unknown theme":     "[settings]\ntheme=solar\n",
		"invalid border":    "[settings]\nborder=#11223Z\n",
		"missing hash":      "[settings]\nbackground=ABCDEF\n",
		"short color":       "[settings]\nbackground=#abc\n",
		"short alpha":       "[settings]\nbackground=#11ffcc0\n",
		"nonhex color":      "[settings]\nbackground=#12345g\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "setting.ini")
			if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(path); err == nil {
				t.Fatal("malformed configuration accepted")
			}
		})
	}
}
func TestMalformedConfigCanBeRepaired(t *testing.T) {
	path := filepath.Join(t.TempDir(), "setting.ini")
	if err := os.WriteFile(path, []byte("[hotkey]\nfullscreen=maybe\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("malformed configuration was accepted")
	}
	if err := Save(path, Defaults()); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("repaired configuration could not be loaded: %v", err)
	}
	if got.Hotkey != "!q" {
		t.Fatalf("repaired hotkey = %q, want !q", got.Hotkey)
	}
}

func TestParseHotkey(t *testing.T) {
	for input, want := range map[string]string{
		"!q": "!Q", "#^+!a": "^!+#A", "f1": "F1", "F12": "F12", "7": "7",
	} {
		h, err := ParseHotkey(input)
		if err != nil {
			t.Errorf("ParseHotkey(%q): %v", input, err)
			continue
		}
		if got := h.AHK(); got != want {
			t.Errorf("ParseHotkey(%q).AHK() = %q, want %q", input, got, want)
		}
	}
	for _, input := range []string{"", "!", "^^a", "F0", "F25", "abc", "!a b"} {
		if _, err := ParseHotkey(input); err == nil {
			t.Errorf("ParseHotkey(%q) accepted malformed hotkey", input)
		}
	}
}
