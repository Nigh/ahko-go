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
