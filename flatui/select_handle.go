package flatui

import (
	"strconv"
	"strings"

	"github.com/lunguini/flatte"
)

// Handle applies ev to the select laid out with id (Layout or
// LayoutWithButton) and reports whether it used it. It is the whole of a
// pop-up button, as a native one behaves: give it its keys while it has
// focus or is open, and every pointer event while it is open (IsOpen), before
// the app's own handling; a used event is the select's alone. The app keeps
// focus (Tab still moves it: an open list closes and Tab is the app's).
//
// Closed, with focus:
//
//	Space, Enter, ↑/↓, ⌥↓   open the list, the chosen option highlighted
//	a letter               chooses the next option starting with what was typed
//
// Open:
//
//	↑/↓                    the previous or next option
//	Home/End, ⌘↑/⌘↓        the first or last (a searchable select's Home/End
//	                       are its query's)
//	Page Up/Down           ten options up or down
//	Enter, Space           choose the highlighted option and close
//	Esc                    close without choosing
//	Tab                    close; the app moves focus
//	a letter               highlight the next option starting with what was typed
//	                       (a searchable select types it into its query instead)
//
// The pointer: a press on the button opens or closes the list; a press on
// an option chooses it, and so does releasing on one after pressing the
// button and dragging to it; hovering an option highlights it; the wheel
// over the list scrolls it. A press anywhere else closes the list and goes
// no further (as a macOS menu takes the click that dismisses it), nor does
// its release; the wheel elsewhere is taken too, so nothing scrolls under
// an open list. A window losing focus (FocusEvent) closes it, and the
// event stays the app's too; a resize leaves it open, anchored under its
// button wherever that goes.
func (s *Select) Handle(id string, ev flatte.Event) bool {
	switch e := ev.(type) {
	case flatte.KeyEvent:
		return s.handleKey(e)
	case flatte.MouseEvent:
		return s.handleMouse(id, e)
	case flatte.FocusEvent:
		if !e.Focused {
			s.Close()
		}
	}
	return false
}

// selectPage is how far Page Up and Page Down move the highlight.
const selectPage = 10

func (s *Select) handleKey(e flatte.KeyEvent) bool {
	if _, ok := typedRune(e); !ok {
		s.typed = "" // type-to-select starts again
	}
	if !s.open {
		switch {
		case e.Key == flatte.KeyEnter && e.Mod == 0, isSpace(e),
			(e.Key == flatte.KeyUp || e.Key == flatte.KeyDown) && e.Mod&^flatte.ModAlt == 0:
			s.Open()
			return s.open
		}
		if r, ok := typedRune(e); ok {
			if i := s.typeAheadFrom(r, s.selected); i >= 0 {
				s.selected = i
				s.filter()
			}
			return true
		}
		return false
	}
	switch {
	case e.Key == flatte.KeyEscape:
		s.Close()
		return true
	case e.Key == flatte.KeyTab:
		s.Close()
		return false
	case e.Key == flatte.KeyEnter, isSpace(e) && !s.searchable:
		s.Confirm()
		return true
	}
	lineKey := e.Key == flatte.KeyHome || e.Key == flatte.KeyEnd // a query's own
	if to, ok := navTo(e, s.list.Cursor(), len(s.shown), selectPage); ok && (!s.searchable || !lineKey) {
		s.list.Select(to)
		return true
	}
	if s.searchable {
		s.Edit(e)
		return true // an open list has the keyboard
	}
	if r, ok := typedRune(e); ok {
		if i := s.typeAheadFrom(r, s.Highlighted()); i >= 0 {
			for k, o := range s.shown {
				if o == i {
					s.list.Select(k)
				}
			}
		}
	}
	return true // an open list has the keyboard
}

func isSpace(e flatte.KeyEvent) bool {
	return e.Key == flatte.KeyCharacter && e.Rune == ' ' && e.Mod&^flatte.ModShift == 0
}

// typeAheadFrom is the option type-to-select picks after from, -1 for none.
func (s *Select) typeAheadFrom(r rune, from int) int {
	return typeAhead(&s.typed, r, from, len(s.options), func(i int) string { return s.options[i] })
}

func (s *Select) handleMouse(id string, e flatte.MouseEvent) bool {
	k, onOption := s.optionAt(id, e.Target)
	ours := e.Target == id || strings.HasPrefix(e.Target, id+":")
	switch e.Action {
	case flatte.MousePress:
		if isWheel(e) {
			return s.scroll(ours, e)
		}
		switch {
		case e.Target == id && e.Button == flatte.MouseLeft:
			s.Toggle()
		case onOption && e.Button == flatte.MouseLeft:
			s.Select(s.shown[k])
		case !s.open:
			return false
		case !ours:
			s.Close() // the click that dismisses a menu goes no further
		}
		s.pressed = true
		return true
	case flatte.MouseRelease:
		if !s.pressed {
			return false
		}
		s.pressed = false
		if onOption && s.open { // pressed on the button, released on an option
			s.Select(s.shown[k])
		}
		return true
	case flatte.MouseMotion:
		if onOption && s.open {
			s.list.Select(k)
			return true
		}
		return s.pressed // a drag from a press of ours
	}
	if isWheel(e) {
		return s.scroll(ours, e)
	}
	return false
}

// scroll takes a wheel event while the list is open: over the list it
// scrolls it, elsewhere nothing scrolls.
func (s *Select) scroll(ours bool, e flatte.MouseEvent) bool {
	if !s.open {
		return false
	}
	if ours {
		s.list.Scroll(wheelRows(&s.wheel, e))
	}
	return true
}

// optionAt is the shown row target names in the select laid out with id.
func (s *Select) optionAt(id, target string) (int, bool) {
	n, ok := strings.CutPrefix(target, optionPrefix(id))
	if !ok {
		return 0, false
	}
	k, err := strconv.Atoi(n)
	return k, err == nil && k >= 0 && k < len(s.shown)
}
