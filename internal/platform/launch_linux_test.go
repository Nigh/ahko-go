package platform

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Nigh/ahko-go/internal/scanner"
)

func TestLaunchLinux(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "[q]test ; example")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho ran > marker\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := Launch(path, scanner.Admin); err == nil {
		t.Fatal("accepted elevation")
	}
	if err := Launch(path, scanner.Standard); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(dir, "marker")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("executable did not run")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
