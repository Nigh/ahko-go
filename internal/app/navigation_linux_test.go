package app

import (
	"testing"

	"github.com/Nigh/ahko-go/internal/launcher"
	"github.com/Nigh/ahko-go/internal/scanner"
	"github.com/egoist/mygo/ui"
)

func TestFocusedNavigation(t *testing.T) {
	a := newApplication()
	a.rootItems = []scanner.Item{{Name: "Group", Path: "group", Directory: true, Key: "q", Children: []scanner.Item{{Name: "Child", Path: "child", Key: "q"}}}}
	a.state.Show()
	a.refreshPage()
	tester := ui.NewTester(a.launcherView, launcher.LauncherBaseWidth, launcher.LauncherBaseHeight)
	defer tester.Close()
	tester.Frame()
	tester.Key(0, ui.KeyQ)
	tester.KeyRepeat(0, ui.KeyQ)
	if a.state.Category != 0 || !a.state.Visible {
		t.Fatal("expected child page after holding Q")
	}
	tester.Key(0, ui.KeyBackquote)
	if a.state.Category != -1 || !a.state.Visible {
		t.Fatal("expected root page")
	}
	tester.Key(0, ui.KeyEscape)
	if a.state.Visible {
		t.Fatal("Escape did not dismiss launcher")
	}
}

func TestDesktopShortcutStatus(t *testing.T) {
	a := newApplication()
	a.beginSettings()
	preferred := a.shortcutDraft.Peek()
	tester := ui.NewTester(a.settingsView, 680, 680)
	defer tester.Close()
	tester.Frame()
	a.shortcutBound("")
	tester.Frame()
	if !a.shortcutDeclined || !tester.HasText("No shortcut assigned. Save to retry, or run ahko again to show it.") {
		t.Fatal("declined binding must allow retry")
	}
	a.shortcutBound("Ctrl+F8")
	tester.Frame()
	if a.shortcutDeclined || !tester.HasText("Desktop shortcut: Ctrl+F8") || a.shortcutDraft.Peek() != preferred {
		t.Fatal("desktop binding should be shown separately from the preference")
	}
}
