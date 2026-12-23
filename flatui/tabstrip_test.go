package flatui

import (
	"slices"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatest"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

// stripApp is a kit.Tabs strip of documents worked by a TabStrip alone:
// the app applies the changes it reports.
type stripApp struct {
	docs  []string
	strip TabStrip
	rects map[string]layout.Rect
}

func (s *stripApp) tabs() []kit.Tab {
	tabs := make([]kit.Tab, len(s.docs))
	for i, d := range s.docs {
		tabs[i] = kit.Tab{ID: "tab:" + d, Label: d, Close: "close:" + d}
	}
	return tabs
}

func startStrip(t *testing.T, docs ...string) *flatest.Driver[stripApp] {
	t.Helper()
	s := &stripApp{docs: docs}
	s.strip.SetTabs(s.tabs())
	d := flatest.StartWith(flatte.App[stripApp]{State: s,
		Handle: func(s *stripApp, ev flatte.Event, _ flatte.Effects[stripApp]) {
			if l, ok := ev.(flatte.LayoutEvent); ok {
				s.rects = l.Rects
			}
			change, _ := s.strip.Handle(ev)
			switch change.Kind {
			case TabClose:
				s.docs = slices.Delete(s.docs, change.Index, change.Index+1)
			case TabMove:
				doc := s.docs[change.Index]
				s.docs = slices.Insert(slices.Delete(s.docs, change.Index, change.Index+1), change.To, doc)
			}
			s.strip.SetTabs(s.tabs())
		},
		View: func(s *stripApp, _ flatte.RenderContext) flatte.Frame {
			return flatte.Frame{Root: layout.Col{Children: []layout.Node{
				s.strip.Layout(kit.Tabs{ID: "strip", Tabs: s.tabs()}), layout.NewSpacer(),
			}}}
		},
	}, flatest.Options{Width: 90, Height: 6})
	t.Cleanup(d.Close)
	return d
}

func mouseOn(t *testing.T, d *flatest.Driver[stripApp], id string, dx int, b flatte.MouseButton, a flatte.MouseAction) {
	t.Helper()
	r, ok := d.State().rects[id]
	if !ok {
		t.Fatalf("%s is not laid out", id)
	}
	x := r.X + dx
	if dx < 0 {
		x = r.X + r.W + dx
	}
	d.Send(flatte.MouseEvent{X: x, Y: r.Y + r.H/2, Button: b, Action: a})
}

func TestTabStripKeys(t *testing.T) {
	var s TabStrip
	s.SetTabs([]kit.Tab{{ID: "a"}, {ID: "b"}, {ID: "c"}})
	cmd := flatte.ModShift | flatte.ModSuper
	for k, step := range []struct {
		ev   flatte.KeyEvent
		want int
	}{
		{flatte.KeyEvent{Key: flatte.KeyRight}, 1},
		{flatte.KeyEvent{Key: flatte.KeyEnd}, 2},
		{flatte.KeyEvent{Key: flatte.KeyRight}, 2},                          // the arrows stop at the ends
		{flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: ']', Mod: cmd}, 0}, // ⇧⌘] wraps
		{flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: '[', Mod: cmd}, 2},
		{flatte.KeyEvent{Key: flatte.KeyTab, Mod: flatte.ModCtrl}, 0},
		{flatte.KeyEvent{Key: flatte.KeyTab, Mod: flatte.ModCtrl | flatte.ModShift}, 2},
		{flatte.KeyEvent{Key: flatte.KeyHome}, 0},
	} {
		if _, used := s.Handle(step.ev); !used || s.Active != step.want {
			t.Fatalf("step %d: active %d (used %v), want %d", k, s.Active, used, step.want)
		}
	}
	if _, used := s.Handle(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'x'}); used {
		t.Fatal("a letter is the app's")
	}
}

// A click shows a tab, its close action or a middle click closes it, and a
// drag moves it, the insertion line shown while it is held.
func TestTabStripPointer(t *testing.T) {
	d := startStrip(t, "a.go", "b.go", "c.go", "d.go")
	mouseOn(t, d, "tab:c.go", 1, flatte.MouseLeft, flatte.MousePress)
	mouseOn(t, d, "tab:c.go", 1, flatte.MouseLeft, flatte.MouseRelease)
	if a := d.State().strip.Active; a != 2 {
		t.Fatalf("a click showed tab %d", a)
	}
	mouseOn(t, d, "close:a.go", 0, flatte.MouseLeft, flatte.MousePress)
	if s := d.State(); s.docs[0] != "b.go" || len(s.docs) != 3 || s.docs[s.strip.Active] != "c.go" {
		t.Fatalf("closing a.go: %v, active %d", s.docs, s.strip.Active)
	}
	mouseOn(t, d, "tab:d.go", 1, flatte.MouseMiddle, flatte.MousePress)
	if s := d.State(); len(s.docs) != 2 || s.docs[s.strip.Active] != "c.go" {
		t.Fatalf("middle-clicking d.go: %v, active %d", s.docs, s.strip.Active)
	}
	// Drag c.go (shown) before b.go.
	mouseOn(t, d, "tab:c.go", 1, flatte.MouseLeft, flatte.MousePress)
	mouseOn(t, d, "tab:b.go", 0, flatte.MouseLeft, flatte.MouseMotion)
	if _, ok := d.State().rects["strip.insert"]; !ok {
		t.Fatal("no insertion line while dragging")
	}
	mouseOn(t, d, "tab:b.go", 0, flatte.MouseLeft, flatte.MouseRelease)
	if s := d.State(); !slices.Equal(s.docs, []string{"c.go", "b.go"}) || s.strip.Active != 0 {
		t.Fatalf("dragging c.go first: %v, active %d", s.docs, s.strip.Active)
	}
	// Esc puts a dragged tab back.
	mouseOn(t, d, "tab:c.go", 1, flatte.MouseLeft, flatte.MousePress)
	mouseOn(t, d, "tab:b.go", -1, flatte.MouseLeft, flatte.MouseMotion)
	d.Send(flatte.KeyEvent{Key: flatte.KeyEscape})
	mouseOn(t, d, "tab:b.go", -1, flatte.MouseLeft, flatte.MouseRelease)
	if s := d.State(); !slices.Equal(s.docs, []string{"c.go", "b.go"}) {
		t.Fatalf("Esc during a drag: %v", s.docs)
	}
}
