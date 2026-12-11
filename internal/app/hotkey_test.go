package app

import (
	"testing"

	"github.com/Nigh/ahko-go/internal/config"
)

func TestShortcutConversionRoundTrip(t *testing.T) {
	for _, raw := range []string{"!q", "#^+!a", "F12", "^7"} {
		spec, err := config.ParseHotkey(raw)
		if err != nil {
			t.Fatal(err)
		}
		accelerator, _, err := acceleratorFromAHK(raw)
		if err != nil {
			t.Fatalf("acceleratorFromAHK(%q): %v", raw, err)
		}
		got, err := ahkFromAccelerator(accelerator)
		if err != nil {
			t.Fatalf("ahkFromAccelerator(%q): %v", accelerator, err)
		}
		if got != spec.AHK() {
			t.Errorf("round trip for %q = %q, want %q", raw, got, spec.AHK())
		}
	}
	if _, err := ahkFromAccelerator("Alt+Unknown+Q"); err == nil {
		t.Fatal("accepted unsupported shortcut modifier")
	}
}
