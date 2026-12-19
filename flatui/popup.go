package flatui

import "github.com/lunguini/flatte"

// Popup is whether a popover is open, with a native popover's dismissal:
// the app keeps it, lays the popover out while IsOpen (kit.Popover{ID:
// id + ":menu", Anchor: id}, or any nodes with IDs "id:…"), and gives
// Handle its events. Select keeps one for its list.
type Popup struct {
	open    bool
	pressed bool // a press Handle took: its release is Handle's too
}

// IsOpen reports whether the popover is shown; Open, Close and Toggle
// show or hide it.
func (p Popup) IsOpen() bool { return p.open }
func (p *Popup) Open()       { p.open = true }
func (p *Popup) Close()      { p.open = false }
func (p *Popup) Toggle()     { p.open = !p.open }

// Captures reports whether this popup gets m before other controls. It
// keeps a dismissing press through its drag and release, even after the
// popup closes. Give Handle the trigger's own clicks as well.
func (p Popup) Captures(m flatte.MouseEvent) bool {
	return p.open || p.pressed && (m.Action == flatte.MouseRelease || m.Action == flatte.MouseMotion)
}

// Handle applies ev to the popover opened from the node with ID id (its
// trigger), whose own nodes have IDs "id:…", and reports whether it used
// it. Give it the trigger's pointer events, and every key and pointer
// event while open, and any remaining pointer events for which Captures
// returns true. Events it does not use
// (a click on the popover's rows, other keys) are the app's.
//
//	a left press on id   opens or closes it
//	Esc                  closes it
//	a press elsewhere    closes it and goes no further, nor its release
//	                     (as a macOS popover takes the click that dismisses it)
//	the wheel elsewhere  is taken: nothing scrolls under it
//	FocusEvent off       closes it (the event stays the app's)
func (p *Popup) Handle(id string, ev flatte.Event) bool {
	switch e := ev.(type) {
	case flatte.KeyEvent:
		if p.open && e.Key == flatte.KeyEscape {
			p.open = false
			return true
		}
	case flatte.MouseEvent:
		if e.Action == flatte.MousePress && e.Target == id && e.Button == flatte.MouseLeft {
			p.open, p.pressed = !p.open, true
			return true
		}
		return p.dismiss(id, e)
	case flatte.FocusEvent:
		if !e.Focused {
			p.open, p.pressed = false, false
		}
	}
	return false
}

// dismiss is what an open popover does with a pointer event that is not
// its trigger's press: a press outside closes it and is taken, as is its
// release and the wheel outside; events on its own nodes are not taken.
func (p *Popup) dismiss(id string, e flatte.MouseEvent) bool {
	if e.Action == flatte.MouseMotion && p.pressed {
		return true
	}
	if e.Action == flatte.MouseRelease && p.pressed {
		p.pressed = false
		return true
	}
	if !p.open || over(id, e.Target) {
		return false
	}
	switch {
	case isWheel(e):
		return true
	case e.Action == flatte.MousePress:
		p.open, p.pressed = false, true
		return true
	}
	return false
}
