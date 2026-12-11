package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyExistingConfig(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "portable.ini")
	destination := filepath.Join(dir, "fallback", "setting.ini")
	want := []byte("[dir]\npath=C:\\tools\n[update]\nmirror=1\n")
	if err := os.WriteFile(source, want, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
		t.Fatal(err)
	}
	if err := copyExistingConfig(source, destination); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("migrated config = %q, want %q", got, want)
	}
	if err := os.WriteFile(destination, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := copyExistingConfig(source, destination); err != nil {
		t.Fatal(err)
	}
	got, err = os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "keep" {
		t.Fatalf("existing fallback overwritten: %q", got)
	}
}
