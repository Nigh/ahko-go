package main

import "testing"

func TestStartupElevation(t *testing.T) {
	if !shouldRequestElevation(nil) {
		t.Fatal("manual launch skipped UAC")
	}
	for _, args := range [][]string{
		{"--ahko-startup-task"},
		{"--confirm-update", "token"},
		{"--restart-after-update"},
	} {
		if shouldRequestElevation(args) {
			t.Errorf("%q must retain inherited privileges", args)
		}
	}
}
