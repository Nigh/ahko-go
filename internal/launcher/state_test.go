package launcher

import "testing"

func TestStateNavigation(t *testing.T) {
	var s State
	if !s.Enter(3) || !s.Visible || s.Category != 3 {
		t.Fatalf("Enter: %+v", s)
	}
	s.Back()
	if !s.Visible || s.Category != -1 {
		t.Fatalf("Back from category: %+v", s)
	}
	s.Back()
	if s.Visible {
		t.Fatalf("Back from root: %+v", s)
	}
	if !s.Enter(2) {
		t.Fatal("Enter rejected valid category")
	}
	s.Show()
	if !s.Visible || s.Category != -1 {
		t.Fatalf("Show did not open root: %+v", s)
	}
	s.Enter(1)
	s.Escape()
	if s.Visible || s.Category != -1 {
		t.Fatalf("Escape: %+v", s)
	}
	s.Enter(0)
	s.Launch()
	if s.Visible || s.Category != -1 {
		t.Fatalf("Launch: %+v", s)
	}
	if s.Enter(-1) {
		t.Fatal("Enter accepted root as category")
	}
}

func TestKeyEdges(t *testing.T) {
	var keys KeyEdges
	if !keys.Down("q") || keys.Down("q") {
		t.Fatal("duplicate keydown was not suppressed")
	}
	keys.Release("q")
	if !keys.Down("q") {
		t.Fatal("released keydown was suppressed")
	}
}
