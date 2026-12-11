package launcher

import "math"

type Rect struct{ X, Y, Width, Height int }
type Point struct{ X, Y int }

type LayoutItem struct {
	Key  string
	X, Y float64
}

var KeyboardLayout = [...]LayoutItem{
	{"1", 0, 0}, {"2", 1, 0}, {"3", 2, 0}, {"4", 3, 0},
	{"q", 0.5, 1}, {"w", 1.5, 1}, {"e", 2.5, 1}, {"r", 3.5, 1},
	{"a", 1, 2}, {"s", 2, 2}, {"d", 3, 2}, {"f", 4, 2},
	{"z", 1.5, 3}, {"x", 2.5, 3}, {"c", 3.5, 3}, {"v", 4.5, 3},
}

func SelectDisplay(showAt int, displays []Rect, primary int, mouse Point, foreground Rect) int {
	if len(displays) == 0 {
		return -1
	}
	valid := func(i int) bool { return i >= 0 && i < len(displays) }
	switch {
	case showAt == 0 && valid(primary):
		return primary
	case showAt >= 1 && showAt <= 9 && valid(showAt-1):
		return showAt - 1
	case showAt == 10:
		for i, d := range displays {
			if contains(d, mouse.X, mouse.Y) {
				return i
			}
		}
	case showAt == 11 && foreground.Width > 0 && foreground.Height > 0:
		for i, d := range displays {
			if contains(d, foreground.X+foreground.Width/2, foreground.Y+foreground.Height/2) {
				return i
			}
		}
	}
	for i, d := range displays {
		if contains(d, mouse.X, mouse.Y) {
			return i
		}
	}
	if valid(primary) {
		return primary
	}
	return -1
}

func contains(r Rect, x, y int) bool {
	return x >= r.X && y >= r.Y && x < r.X+r.Width && y < r.Y+r.Height
}

const LauncherBaseWidth = 804
const LauncherBaseHeight = 534

func LauncherScale(workArea Rect, requested float64) float64 {
	if math.IsNaN(requested) || math.IsInf(requested, 0) || requested <= 0 {
		requested = 1
	}
	scale := math.Max(0.5, math.Min(requested, 2))
	if workArea.Width > 0 {
		scale = math.Min(scale, float64(workArea.Width)/LauncherBaseWidth)
	}
	if workArea.Height > 0 {
		scale = math.Min(scale, float64(workArea.Height)/LauncherBaseHeight)
	}
	return math.Max(scale, 0.01)
}

func IsFullscreen(bounds, monitor Rect, visible, minimized, maximized, shellWindow bool) bool {
	return visible && !minimized && !maximized && !shellWindow &&
		bounds.Width > 0 && bounds.Height > 0 && bounds == monitor
}
