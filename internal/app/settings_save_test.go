package app

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Nigh/ahko-go/internal/config"
	"github.com/egoist/mygo/ui"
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

func TestAppearancePreviewAndCancel(t *testing.T) {
	a := newApplication()
	a.cfg.Theme, a.cfg.Background, a.cfg.Border, a.cfg.Opacity = "sakura", "#223344", "#8090AA", 65
	a.beginSettings()
	tester := ui.NewTester(a.settingsView, 600, 680)
	t.Cleanup(tester.Close)
	click := func(label string) {
		t.Helper()
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !tester.HasText("樱花") || tester.HasText("Background color") || tester.HasText("Border color") {
		t.Fatal("illustrated themes must hide Simple colors")
	}
	click("Theme")
	click("Simple")
	click("Background palette")
	click("Red")
	tester.Key(0, ui.KeyEscape)
	click("Border palette")
	click("Hex")
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Type("#ABCD1280")
	tester.Key(0, ui.KeyEscape)
	a.previewOpacity.Set(80)
	tester.Frame()
	if a.previewTheme.Peek() != "simple" || a.previewBackground.Peek() != "#EF4444" || a.previewBorder.Peek() != "#ABCD1280" {
		t.Fatalf("picker preview: %s %s %s", a.previewTheme.Peek(), a.previewBackground.Peek(), a.previewBorder.Peek())
	}
	if a.cfg.Theme != "sakura" || a.cfg.Background != "#223344" || a.cfg.Border != "#8090AA" || a.cfg.Opacity != 65 {
		t.Fatal("appearance edits changed saved values")
	}
	click("Reset Background")
	if a.previewBackground.Peek() != "" || a.previewBorder.Peek() != "#ABCD1280" {
		t.Fatal("background reset must clear only the background")
	}
	click("Theme")
	click("霓虹")
	if a.previewTheme.Peek() != "neon" || a.previewBorder.Peek() != "#ABCD1280" || tester.HasText("Border color") {
		t.Fatal("illustrated themes must hide but retain Simple colors")
	}
	click("Theme")
	click("Simple")
	click("Reset Border")
	if a.previewBorder.Peek() != "" {
		t.Fatal("border reset did not clear the custom color")
	}
	click("Cancel")
	if a.previewTheme.Peek() != "sakura" || !tester.HasText("樱花") || a.previewBackground.Peek() != "#223344" ||
		a.previewBorder.Peek() != "#8090AA" || a.previewOpacity.Peek() != 65 {
		t.Fatal("cancel did not restore the saved appearance")
	}
}

func TestAdministratorStartupOption(t *testing.T) {
	a := newApplication()
	a.startupReady.Set(true)
	tester := ui.NewTester(a.startupSettings, 600, 240)
	t.Cleanup(tester.Close)
	if err := tester.Click("Start with Windows as administrator"); err != nil {
		t.Fatal(err)
	}
	if !a.autoStartDraft.Get() || !tester.HasText("Windows will start ahko at sign-in") {
		t.Fatal("enabling startup did not show the sign-in notice")
	}
}

func TestBeginSettingsUsesStartupTaskState(t *testing.T) {
	a := newApplication()
	a.cfg.AutoStart = false
	a.startupOn = true
	a.startupReady.Set(true)
	a.beginSettings()
	if !a.autoStartDraft.Get() {
		t.Fatal("settings ignored current startup task state")
	}

	a.startupReady.Set(false)
	a.cfg.AutoStart = true
	a.beginSettings()
	if !a.autoStartDraft.Get() {
		t.Fatal("settings ignored saved values while startup task state was unavailable")
	}
}
