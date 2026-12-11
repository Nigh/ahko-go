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
	a.rootItems = []scanner.Item{{
		Name: "Tools", Path: `C:\Watch\Tools`, Key: "q", Directory: true,
		Children: []scanner.Item{{Name: "Calculator", Path: `C:\Watch\Tools\Calculator.exe`, Key: "1"}},
	}}
	for _, item := range a.rootItems {
		a.iconLoading[item.Path] = true
		for _, child := range item.Children {
			a.iconLoading[child.Path] = true
		}
	}
	a.refreshPage()

	tester := ui.NewTester(a.launcherView, launcher.LauncherBaseWidth, launcher.LauncherBaseHeight)
	t.Cleanup(tester.Close)
	if !tester.HasText("ahko") || !tester.HasText("More") || !tester.HasText("Tools") {
		t.Fatalf("root view texts = %q", tester.Texts())
	}
	if err := tester.Click("Tools, key Q"); err != nil {
		t.Fatal(err)
	}
	if a.state.Category != 0 || a.title.Peek() != "Tools" || !tester.HasText("Calculator") {
		t.Fatalf("category navigation state = %d, title %q, texts %q", a.state.Category, a.title.Peek(), tester.Texts())
	}
	if untracked := tester.Untracked(); len(untracked) != 0 {
		t.Errorf("untracked UI signal reads: %v", untracked)
	}
}
