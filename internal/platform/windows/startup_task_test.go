//go:build windows

package windows

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartupTaskFileExists(t *testing.T) {
	root := t.TempDir()
	exists, err := startupTaskFileExists(root)
	if err != nil || exists {
		t.Fatalf("missing task = (%v, %v), want (false, nil)", exists, err)
	}
	path := filepath.Join(root, "System32", "Tasks", "ahko-go")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("task"), 0600); err != nil {
		t.Fatal(err)
	}
	exists, err = startupTaskFileExists(root)
	if err != nil || !exists {
		t.Fatalf("existing task = (%v, %v), want (true, nil)", exists, err)
	}
	if _, err := startupTaskFileExists(""); err == nil {
		t.Fatal("empty SystemRoot accepted")
	}
}
