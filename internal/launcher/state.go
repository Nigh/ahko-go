package launcher

type State struct {
	Visible  bool
	Category int
}

func (s *State) Show() { s.Visible, s.Category = true, -1 }

func (s *State) Hide() { s.Visible = false }

func (s *State) Escape() { s.Visible, s.Category = false, -1 }

func (s *State) Back() {
	if s.Category >= 0 {
		s.Category = -1
	} else {
		s.Hide()
	}
}

func (s *State) Enter(category int) bool {
	if category < 0 {
		return false
	}
	s.Visible, s.Category = true, category
	return true
}

func (s *State) Launch() { s.Visible, s.Category = false, -1 }

type KeyEdges struct{ down map[string]struct{} }

func (k *KeyEdges) Down(key string) bool {
	if k.down == nil {
		k.down = make(map[string]struct{})
	}
	if _, ok := k.down[key]; ok {
		return false
	}
	k.down[key] = struct{}{}
	return true
}

func (k *KeyEdges) Release(key string) { delete(k.down, key) }
