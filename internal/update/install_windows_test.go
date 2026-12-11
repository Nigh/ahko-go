//go:build windows

package update

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateReadinessPath(t *testing.T) {
	valid := filepath.Join(os.TempDir(), "ahko-update-ready-123.tmp")
	if err := validateReadinessPath(valid); err != nil {
		t.Fatalf("valid readiness path: %v", err)
	}
	for _, path := range []string{
		filepath.Join(t.TempDir(), "ahko-update-ready-123.tmp"),
		filepath.Join(os.TempDir(), "other.tmp"),
	} {
		if err := validateReadinessPath(path); err == nil {
			t.Errorf("accepted invalid readiness path %q", path)
		}
	}
}

func TestSignalHelperStatus(t *testing.T) {
	marker, err := os.CreateTemp("", "ahko-update-ready-*.tmp")
	if err != nil {
		t.Fatal(err)
	}
	path := marker.Name()
	if err := marker.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := signalHelperStatus(path, "ready"); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(path)
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "ready" {
		t.Fatalf("readiness status = %q, want ready", got)
	}
	if err := signalHelperStatus(path, "again"); err == nil {
		t.Fatal("overwrote existing status")
	}
}
