//go:build windows

package main

import (
	"os"
	"testing"

	platform "github.com/Nigh/ahko-go/internal/platform/windows"
	"golang.org/x/sys/windows"
)

func TestStartupElevation(t *testing.T) {
	original := os.Args
	defer func() { os.Args = original }()
	os.Args = []string{original[0], "--elevated"}
	elevated := windows.GetCurrentProcessToken().IsElevated()
	if relaunched, err := platform.RequireAdministrator(); relaunched || (err == nil) != elevated {
		t.Fatalf("elevated=%v, relaunched=%v, startup error=%v", elevated, relaunched, err)
	}
}
