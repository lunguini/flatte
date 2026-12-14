package flatui

import (
	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// Toggle is a checkbox's or a switch's state: on or off, and whether it
// takes input. The app keeps it and lays it out with Layout; Handle is the
// whole of its behaviour.
type Toggle struct {
	Checked, Disabled bool
}

// Handle applies ev to the toggle laid out with id and reports whether it
// used it: give it its keys while it has focus and the pointer events on
// it. A disabled toggle uses nothing.
//
//	Space          flips it
//	a left press   on it flips it
func (t *Toggle) Handle(id string, ev flatte.Event) bool {
	if t.Disabled {
		return false
	}
	switch e := ev.(type) {
	case flatte.KeyEvent:
		if !isSpace(e) {
			return false
		}
	case flatte.MouseEvent:
		if e.Target != id || e.Action != flatte.MousePress || e.Button != flatte.MouseLeft {
			return false
		}
	default:
		return false
	}
	t.Checked = !t.Checked
	return true
}

// Layout is the toggle as a layout.Toggle of kind (a checkbox, a switch)
// with ID id and label; focused rings it (give it keyboard focus only, as
// FocusRing.Ring does).
func (t Toggle) Layout(id string, kind layout.ToggleKind, label string, focused bool) layout.Toggle {
	return layout.Toggle{NodeBase: layout.NodeBase{ID: id}, Kind: kind, Label: label, Checked: t.Checked, Disabled: t.Disabled, Focused: focused && !t.Disabled}
}

// Slider is a slider's state: a value from 0 to 1, its stops (Steps, as
// layout.Slider's; 0: free), and whether it takes input. The app keeps it
// and lays it out with Layout; Handle is the whole of its behaviour.
type Slider struct {
	Value    float64
	Steps    int
	Disabled bool

	held bool        // a terminal's press, followed to its release
	rect layout.Rect // the slider's rect at the press
}

// Handle applies ev to the slider laid out with id and reports whether it
// used it: give it its keys while it has focus and every pointer event
// (it takes those on it, and a drag of its own). A disabled slider uses
// nothing.
//
//	←/↓, →/↑       a stop (a twentieth when free)
//	Page Up/Down   a fifth (at least a stop)
//	Home/End       the minimum or maximum
//	a press, a drag  the value under the pointer: a window's (MouseEvent.Value,
//	               to the release; Escape puts the old value back), or a
//	               terminal's column, followed wherever the pointer goes
//	               until the release (give Handle every pointer event)
func (s *Slider) Handle(id string, ev flatte.Event) bool {
	if s.Disabled {
		return false
	}
	step := 0.05
	if s.Steps > 1 {
		step = 1 / float64(s.Steps-1)
	}
	page := max(step, 0.2)
	switch e := ev.(type) {
	case flatte.KeyEvent:
		if e.Mod != 0 {
			return false
		}
		switch e.Key {
		case flatte.KeyLeft, flatte.KeyDown:
			s.set(s.Value - step)
		case flatte.KeyRight, flatte.KeyUp:
			s.set(s.Value + step)
		case flatte.KeyPageDown:
			s.set(s.Value - page)
		case flatte.KeyPageUp:
			s.set(s.Value + page)
		case flatte.KeyHome:
			s.set(0)
		case flatte.KeyEnd:
			s.set(1)
		default:
			return false
		}
		return true
	case flatte.MouseEvent:
		switch {
		case s.held && e.Action == flatte.MouseMotion:
			s.Value = s.node(id, false).ValueAt(e.X-s.rect.X, s.rect.W)
		case s.held && (e.Action == flatte.MouseRelease || e.Action == flatte.MousePress):
			s.held = false
		case e.Target != id:
			return false
		case e.HasValue:
			s.Value = e.Value
		case e.Action == flatte.MousePress && e.Button == flatte.MouseLeft:
			s.held, s.rect = true, e.TargetRect
			s.Value = s.node(id, false).ValueAt(e.X-e.TargetRect.X, e.TargetRect.W)
		default:
			return false
		}
		return true
	}
	return false
}

func (s *Slider) set(v float64) {
	s.Value = snapTo(v, s.Steps) // on a stop, as it draws
}

// snapTo is v clamped to 0..1 and, with steps stops, on the nearest.
func snapTo(v float64, steps int) float64 {
	v = min(max(v, 0), 1)
	if steps > 1 {
		n := float64(steps - 1)
		v = float64(int(v*n+0.5)) / n
	}
	return v
}

func (s Slider) node(id string, focused bool) layout.Slider {
	return layout.Slider{NodeBase: layout.NodeBase{ID: id}, Value: s.Value, Steps: s.Steps, Disabled: s.Disabled, Focused: focused && !s.Disabled}
}

// Layout is the slider as a layout.Slider with ID id (its width the
// caller's: set W on the result); focused rings it.
func (s Slider) Layout(id string, focused bool) layout.Slider { return s.node(id, focused) }
