package app

import (
	"testing"

	"github.com/Nigh/ahko-go/internal/launcher"
	"github.com/Nigh/ahko-go/internal/scanner"
	"github.com/egoist/mygo/ui"
)

func TestLauncherViewNavigatesCategory(t *testing.T) {
	a := newApplication()
	a.state.Category = -1
	a.state.Show()
	a.rootItems = []scanner.Item{{
		Name: "Tools", Path: `C:\Watch\Tools`, Key: "q", Directory: true,
		Children: []scanner.Item{{Name: "Calculator.exe", Path: `C:\Watch\Tools\Calculator.exe`, Key: "1"}},
	}}
	a.refreshPage()

	tester := ui.NewTester(a.launcherView, launcher.LauncherBaseWidth, launcher.LauncherBaseHeight)
	t.Cleanup(tester.Close)
	if !tester.HasText("ahko") || !tester.HasText("More") || !tester.HasText("Tools") {
		t.Fatalf("root view texts = %q", tester.Texts())
	}
	if err := tester.Click("Tools, key Q"); err != nil {
		t.Fatal(err)
	}
	if a.state.Category != 0 || a.title.Peek() != "Tools" || !tester.HasExactText("Calculator") || tester.HasExactText("Calculator.exe") {
		t.Fatalf("category navigation state = %d, title %q, texts %q", a.state.Category, a.title.Peek(), tester.Texts())
	}
	icon, ok := tester.Find("EXE")
	if !ok || icon.W != 56 || icon.H != 56 || icon.Center().X < 81 || icon.Center().X > 83 {
		t.Fatalf("icon bounds = %+v, want centered 56-DIP square", icon)
	}
	title, ok := tester.Find("Calculator")
	if !ok || title.H < 36 || title.H > 40 || title.Center().X < 81 || title.Center().X > 83 {
		t.Fatalf("title bounds = %+v, want centered two-line area", title)
	}
	a.visualScale.Set(1.5)
	tester.Frame()
	icon, ok = tester.Find("EXE")
	if !ok || icon.W != 84 || icon.H != 84 || icon.Center().X < 121 || icon.Center().X > 125 {
		t.Fatalf("scaled icon bounds = %+v, want centered 84-DIP square", icon)
	}
	if err := tester.Click("Tools"); err != nil {
		t.Fatal(err)
	}
	if a.state.Category != -1 {
		t.Fatalf("category back state = %d, want root", a.state.Category)
	}
	if err := tester.Click("ahko"); err != nil {
		t.Fatal(err)
	}
	if a.state.Visible {
		t.Fatal("launcher remained visible after clicking root title")
	}
	if untracked := tester.Untracked(); len(untracked) != 0 {
		t.Errorf("untracked UI signal reads: %v", untracked)
	}
}
