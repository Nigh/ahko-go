package launcher

import "testing"

func TestSelectDisplay(t *testing.T) {
	displays := []Rect{{-1920, 0, 1920, 1080}, {0, 0, 1280, 720}}
	cases := []struct {
		name       string
		showAt     int
		primary    int
		mouse      Point
		foreground Rect
		want       int
	}{
		{"primary", 0, 1, Point{-100, 10}, Rect{}, 1},
		{"index", 1, 1, Point{5, 5}, Rect{}, 0},
		{"mouse negative origin", 10, 1, Point{-100, 10}, Rect{}, 0},
		{"foreground center", 11, 1, Point{-100, 10}, Rect{-1000, 100, 100, 100}, 0},
		{"invalid foreground fallback mouse", 11, 1, Point{-100, 10}, Rect{}, 0},
		{"invalid fallback mouse", 99, 1, Point{-10, 10}, Rect{}, 0},
		{"missing primary fallback", 0, 9, Point{10, 10}, Rect{}, 1},
		{"primary fallback", 99, 9, Point{5000, 5000}, Rect{}, -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SelectDisplay(tc.showAt, displays, tc.primary, tc.mouse, tc.foreground); got != tc.want {
				t.Fatalf("SelectDisplay() = %d, want %d", got, tc.want)
			}
		})
	}
	if got := SelectDisplay(10, nil, 0, Point{}, Rect{}); got != -1 {
		t.Fatalf("no displays = %d, want -1", got)
	}
}

func TestKeyboardLayout(t *testing.T) {
	keys := "1234qwerasdfzxcv"
	coords := [][2]float64{{0, 0}, {1, 0}, {2, 0}, {3, 0}, {0.5, 1}, {1.5, 1}, {2.5, 1}, {3.5, 1}, {1, 2}, {2, 2}, {3, 2}, {4, 2}, {1.5, 3}, {2.5, 3}, {3.5, 3}, {4.5, 3}}
	if len(KeyboardLayout) != len(keys) {
		t.Fatalf("layout length = %d", len(KeyboardLayout))
	}
	for i, item := range KeyboardLayout {
		if item.Key != string(keys[i]) || item.X != coords[i][0] || item.Y != coords[i][1] {
			t.Errorf("layout[%d] = %+v", i, item)
		}
	}
}

func TestLauncherScale(t *testing.T) {
	if got := LauncherScale(Rect{Width: 1608, Height: 1068}, 10); got != 2 {
		t.Fatalf("upper clamp = %v, want 2", got)
	}
	if got := LauncherScale(Rect{Width: 804, Height: 534}, 1); got != 1 {
		t.Fatalf("baseline fit = %v, want 1", got)
	}
	got := LauncherScale(Rect{Width: 100, Height: 50}, 1)
	if got <= 0 || got > 50.0/LauncherBaseHeight || got > 100.0/LauncherBaseWidth {
		t.Fatalf("small-area scale = %v, does not fit", got)
	}
	if got := LauncherScale(Rect{}, -1); got != 1 {
		t.Fatalf("invalid area/request = %v, want 1", got)
	}
}

func TestFullscreenBounds(t *testing.T) {
	monitor := Rect{-1920, 0, 1920, 1080}
	cases := []struct {
		name      string
		bounds    Rect
		visible   bool
		minimized bool
		shell     bool
		want      bool
		name                                 string
		bounds                               Rect
		want                                 bool
	}{
		{"borderless full screen", monitor, true, false, false, false, true},
		{"maximized full monitor", monitor, true, false, true, false, false},
		{"maximized work area", Rect{-1920, 0, 1920, 1040}, true, false, true, false, false},
		{"hidden", monitor, false, false, false, false, false},
		{"minimized", monitor, true, true, false, false, false},
		{"desktop", monitor, true, false, false, true, false},
		{"empty bounds", Rect{}, true, false, false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsFullscreen(tc.bounds, monitor, tc.visible, tc.minimized, tc.maximized, tc.shell); got != tc.want {
				t.Fatalf("IsFullscreen() = %v, want %v", got, tc.want)
			}
		})
	}
}
