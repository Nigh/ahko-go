package app

import (
	"testing"

	"github.com/Nigh/ahko-go/internal/launcher"
	"github.com/Nigh/ahko-go/internal/platform/windows"
	"github.com/Nigh/ahko-go/internal/scanner"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestSetupClickKeepsLauncherPage(t *testing.T) {
	a := newApplication()
	a.rootItems = []scanner.Item{{Name: "Tools", Path: "tools", Key: "q", Directory: true}}
	a.state.Enter(0)
	a.refreshPage()
	a.keyEdges.Down("Q")
	stopped := false
	a.hookStop = func() { stopped = true }
	tester := ui.NewTester(a.launcherView, launcher.LauncherBaseWidth, launcher.LauncherBaseHeight)
	t.Cleanup(tester.Close)
	if err := tester.Click("Setup"); err != nil {
		t.Fatal(err)
	}
	if !a.settingsPreview.Peek() || !stopped || a.hookStop != nil {
		t.Fatal("Setup did not suspend launcher input")
	}
	a.onHotkey()
	a.handleInput(windows.InputEvent{Key: vkEscape})
	a.backOrHide()
	a.hideLauncher()
	if !a.state.Visible || a.state.Category != 0 || a.title.Peek() != "Tools" {
		t.Fatal("preview lost the current page")
	}
	a.cancelSettings()
	if a.settingsPreview.Peek() || !a.state.Visible || a.state.Category != 0 || !a.keyEdges.Down("Q") {
		t.Fatal("Cancel did not restore the launcher page with fresh key state")
	}
	a.onHotkey()
	if a.state.Visible {
		t.Fatal("hotkey did not resume dismissing the launcher")
	}
}

func TestSetupFromHiddenRestoresVisibility(t *testing.T) {
	a := newApplication()
	a.rootItems = []scanner.Item{{Name: "Tools", Path: "tools", Key: "q", Directory: true}}
	a.showSettings()
	a.previewTheme.Set("ice")
	a.showLauncher() // A second instance must not reset the draft or the previous visibility.
	a.activateKey("q")
	a.watchDraft.Set("")
	a.saveSettings()
	if !a.settingsPreview.Peek() || !a.state.Visible || a.state.Category != -1 || a.previewTheme.Peek() != "ice" || a.status.Peek() == "" {
		t.Fatal("failed validation must keep a non-interactive preview and its draft")
	}
	a.saving.Set(true)
	a.cancelSettings()
	if !a.settingsPreview.Peek() || !a.state.Visible {
		t.Fatal("closing during Save dismissed the preview")
	}
	a.saving.Set(false)
	a.cancelSettings()
	if a.settingsPreview.Peek() || a.state.Visible || a.previewTheme.Peek() != a.cfg.Theme {
		t.Fatal("Cancel did not restore hidden launcher and saved theme")
	}
}

func TestSetupRescanPreservesCategoryByPath(t *testing.T) {
	a := newApplication()
	tools := scanner.Item{Name: "Tools", Path: "tools", Directory: true}
	a.rootItems = []scanner.Item{tools}
	a.state.Enter(0)
	a.showSettings()
	a.closeSettingsPreview()
	a.replaceRootItems([]scanner.Item{{Name: "Other", Path: "other", Directory: true}, tools})
	if !a.state.Visible || a.state.Category != 1 || a.title.Peek() != "Tools" {
		t.Fatal("rescan changed the open category")
	}
	a.replaceRootItems(nil)
	if !a.state.Visible || a.state.Category != -1 {
		t.Fatal("missing category should return to the root")
	}
}

func TestPreviewLayoutKeepsSetupClear(t *testing.T) {
	for _, area := range []mygo.Rectangle{
		{X: -1920, Width: 1920, Height: 1040},
		{Y: -1280, Width: 720, Height: 1280},
		{Width: 1024, Height: 720},
	} {
		preview, setup := previewLayout(area, 680, 680)
		if preview.Width < launcher.LauncherBaseWidth/2 || preview.Height < launcher.LauncherBaseHeight/2 ||
			setup.Width < settingsMinWidth || setup.Height < settingsMinHeight ||
			preview.X+preview.Width > setup.X && preview.Y+preview.Height > setup.Y {
			t.Errorf("unusable preview %+v or setup %+v in %+v", preview, setup, area)
		}
		for _, rect := range []mygo.Rectangle{preview, setup} {
			if rect.X < area.X || rect.Y < area.Y || rect.X+rect.Width > area.X+area.Width || rect.Y+rect.Height > area.Y+area.Height {
				t.Errorf("window %+v outside work area %+v", rect, area)
			}
		}
	}
}
