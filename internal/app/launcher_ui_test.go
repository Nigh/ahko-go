package app

import (
	"math"
	"testing"

	"github.com/Nigh/ahko-go/internal/launcher"
	"github.com/Nigh/ahko-go/internal/scanner"
	"github.com/egoist/mygo/ui"
)

func TestLauncherHeaderMatchesGrid(t *testing.T) {
	a := newApplication()
	a.visibleItems.Set([]scanner.Item{{Name: "One", Key: "1", Path: "one"}, {Name: "Two", Key: "2", Path: "two"}})
	tester := ui.NewTester(a.launcherView, launcher.LauncherBaseWidth, launcher.LauncherBaseHeight)
	t.Cleanup(tester.Close)
	for _, scale := range []float64{1, 1.5} {
		a.visualScale.Set(scale)
		tester.Frame()
		header, ok := tester.Find("Setup")
		first, ok1 := tester.Find("One, key 1")
		second, ok2 := tester.Find("Two, key 2")
		if !ok || !ok1 || !ok2 || header.X != second.X || header.W != second.W ||
			second.Y-header.Y-header.H != second.X-first.X-first.W {
			t.Fatalf("scale %v: header %+v, first %+v, second %+v", scale, header, first, second)
		}
	}
	a.visualScale.Set(1)
	a.previewOpacity.Set(100)
	a.previewBackground.Set("#ff0000")
	a.previewBorder.Set("#00ff00")
	tester.Frame()
	if c := tester.Image().RGBAAt(40, 31); c.R != 255 || c.G != 0 || c.B != 0 {
		t.Fatalf("custom background = %v", c)
	}
	if c := tester.Image().RGBAAt(gridX, 31); c.G != 255 || c.R != 0 || c.B != 0 {
		t.Fatalf("custom border = %v", c)
	}
	a.previewBackground.Set("#ff000080")
	a.previewOpacity.Set(50)
	tester.Frame()
	if c := tester.Image().RGBAAt(40, 31); c.A != 64 {
		t.Fatalf("color alpha × card opacity = %v, want 64", c.A)
	}
	a.previewBackground.Set("#ff0000")
	a.previewOpacity.Set(100)
	for _, theme := range []string{"sakura", "neon", "cyberpunk", "ice", "starry", "blueprint", "magical", "tarot"} {
		a.previewTheme.Set(theme)
		tester.Frame()
		img := tester.Image()
		for _, region := range []struct{ top, height int }{{titleY, titleHeight}, {gridY, cardHeight}} {
			// Right margin excludes labels, icons, rounded corners and outer border.
			first := img.RGBAAt(gridX+96, region.top+8)
			var patterned bool
			for y := region.top + 6; y < region.top+region.height-6 && !patterned; y++ {
				for x := gridX + 96; x < gridX+120; x++ {
					if img.RGBAAt(x, y) != first {
						patterned = true
						break
					}
				}
			}
			if !patterned || (first.R == 255 && first.G == 0 && first.B == 0) {
				t.Errorf("%s at y=%d: missing pattern or Simple fill leaked", theme, region.top)
			}
		}
	}
}

func TestThemeGridHover(t *testing.T) {
	a := newApplication()
	a.previewOpacity.Set(100)
	a.visibleItems.Set([]scanner.Item{{Name: "One", Key: "1", Path: "one"}})
	tester := ui.NewTester(a.launcherView, 320, 200)
	t.Cleanup(tester.Close)
	for _, theme := range []string{"simple", "sakura", "neon", "cyberpunk", "ice", "starry", "blueprint", "magical", "tarot"} {
		a.previewTheme.Set(theme)
		tester.Frame()
		x, y := gridX+96, gridY+80
		before := tester.Image().RGBAAt(x, y)
		if err := tester.Hover("One, key 1"); err != nil {
			t.Fatal(err)
		}
		hover := tester.Image().RGBAAt(x, y)
		if math.Abs(float64(before.R)-float64(hover.R))+math.Abs(float64(before.G)-float64(hover.G))+
			math.Abs(float64(before.B)-float64(hover.B)) < 35 {
			t.Errorf("%s: hover barely changed opaque fill: %v vs %v", theme, before, hover)
		}
		tester.MoveTo(ui.Point{})
		if got := tester.Image().RGBAAt(x, y); got != before {
			t.Errorf("%s: hover remained after leaving tile: %v vs %v", theme, got, before)
		}
	}
}

func TestSetupGridPreview(t *testing.T) {
	a := newApplication()
	a.visibleItems.Set([]scanner.Item{{Name: "One", Key: "1", Path: "one"}})
	tester := ui.NewTester(a.launcherView, launcher.LauncherBaseWidth, launcher.LauncherBaseHeight)
	t.Cleanup(tester.Close)
	a.settingsPreview.Set(true)
	a.previewOpacity.Set(100)
	tester.Frame()
	img := tester.Image()
	for _, place := range launcher.KeyboardLayout {
		x, y := gridX+int(place.X*stepX), gridY+int(place.Y*stepY)
		if img.RGBAAt(x, y+10).A < 128 || img.RGBAAt(x+10, y).A < 128 ||
			img.RGBAAt(x+21, y+10).A != 0 || img.RGBAAt(x+85, y+30).A == 0 {
			t.Errorf("%s: expected transparent notch, key disc and card", place.Key)
		}
	}
	a.settingsPreview.Set(false)
	tester.Frame()
	if tester.HasExactText("Q") || !tester.HasExactText("One") {
		t.Fatalf("after preview: %q", tester.Texts())
	}
}

func TestThemeFrameAndShortcut(t *testing.T) {
	a := newApplication()
	a.visibleItems.Set([]scanner.Item{{Name: "One", Key: "q", Path: "one"}})
	tester := ui.NewTester(a.launcherView, 480, 690)
	t.Cleanup(tester.Close)
	for _, theme := range []string{"sakura", "neon", "cyberpunk", "ice", "starry", "blueprint", "magical", "tarot", "simple"} {
		a.previewTheme.Set(theme)
		for _, scale := range []float64{.5, 1, 2} {
			a.visualScale.Set(scale)
			a.previewOpacity.Set(1)
			tester.Frame()
			key, ok := tester.Find("Q")
			tile, found := tester.Find("One, key Q")
			center := 15 * scale
			if theme == "simple" {
				center = 10 * scale
			}
			if !ok || !found || math.Abs(float64(key.Center().X-tile.X)-center) > .75 ||
				math.Abs(float64(key.Center().Y-tile.Y)-center) > .75 {
				t.Errorf("%s scale %g: shortcut %+v not centered in badge on %+v", theme, scale, key, tile)
			}
		}
		a.visualScale.Set(1)
		tester.Frame()
		img := tester.Image()
		tile, _ := tester.Find("One, key Q")
		for _, pos := range [][2]int{{gridX, titleY + 19}, {int(tile.X), int(tile.Y) + 64}} {
			x, y := pos[0], pos[1]
			var edge uint8
			for i := range 7 {
				edge = max(edge, img.RGBAAt(x+i, y).A)
			}
			if edge < 75 || img.RGBAAt(x+24, y).A > 15 {
				t.Errorf("%s at %d: edge %d, fill %d", theme, y, edge, img.RGBAAt(x+24, y).A)
			}
			if theme != "simple" && theme != "neon" && img.RGBAAt(x, y).A != 0 {
				t.Errorf("%s: extra outer frame at %d,%d", theme, x, y)
			}
		}
	}
}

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
	if !tester.HasText("ahko") || !tester.HasText("Tools") {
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
