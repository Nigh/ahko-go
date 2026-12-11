package app

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Nigh/ahko-go/internal/config"
)

func TestSaveConfigDoesNotOverwriteNewFallback(t *testing.T) {
	userConfig := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", userConfig)
	} else {
		t.Setenv("XDG_CONFIG_HOME", userConfig)
	}
	fallback := filepath.Join(userConfig, "ahko-go", "setting.ini")
	if err := os.MkdirAll(filepath.Dir(fallback), 0700); err != nil {
		t.Fatal(err)
	}
	const existing = "keep existing fallback"
	if err := os.WriteFile(fallback, []byte(existing), 0600); err != nil {
		t.Fatal(err)
	}
	portable := filepath.Join(t.TempDir(), "setting.ini")
	const portableText = "keep portable config"
	if err := os.WriteFile(portable, []byte(portableText), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := saveConfigAt(portable, config.Defaults()); err == nil {
		t.Fatal("save ignored existing fallback precedence")
	}
	gotPortable, err := os.ReadFile(portable)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotPortable) != portableText {
		t.Fatalf("portable config = %q, want %q", gotPortable, portableText)
	}
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blocker, []byte("block"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := saveConfigAt(filepath.Join(blocker, "setting.ini"), config.Defaults()); err == nil {
		t.Fatal("save unexpectedly replaced an existing fallback")
	}
	got, err := os.ReadFile(fallback)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != existing {
		t.Fatalf("fallback = %q, want %q", got, existing)
	}
}
func TestBeginSettingsUsesStartupTaskState(t *testing.T) {
	a := newApplication()
	a.cfg.AutoStart = false
	a.cfg.AutoStartAdmin = false
	a.startupOn = true
	a.startupAdmin = true
	a.startupReady.Set(true)
	a.beginSettings()
	if !a.autoStartDraft.Get() || !a.autoStartAdminDraft.Get() {
		t.Fatal("settings ignored current startup task state")
	}

	a.startupReady.Set(false)
	a.cfg.AutoStart = true
	a.cfg.AutoStartAdmin = true
	a.beginSettings()
	if !a.autoStartDraft.Get() || !a.autoStartAdminDraft.Get() {
		t.Fatal("settings ignored saved values while startup task state was unavailable")
	}
}
