package flatui

import (
	"strconv"
	"strings"

	"github.com/lunguini/flatte"
)

// Handle applies ev to the select laid out with id (Layout,
// LayoutWithButton, LayoutSegmented or LayoutRadios) and reports whether it
// used it. It is the whole of the control, as a native one behaves: give it
// its keys while focused or open, and pointer events on it or for which
// Captures returns true, before the app's own handling. A used event is
// the select's alone. The app keeps focus (Tab still moves it: an open list
// closes and Tab is the app's). A disabled select (SetDisabled) uses
// nothing.
//
// Closed, with focus, as a pop-up button:
//
//	Space, Enter, ↑/↓, ⌥↓   open the list, the chosen option highlighted
//	a letter               chooses the first option starting with what was typed
//	                       (letters a second apart make a prefix; the same
//	                       letter again steps through its options)
//
// Closed, with focus, inline (SetInline: a segmented control, a radio
// group, whose options are all in view):
//
//	←/↑, →/↓               the previous or next option
//	Home/End               the first or last
//	a letter               chooses by name, as above
//
// Open:
//
//	↑/↓                    the previous or next option
//	Home/End, ⌘↑/⌘↓        the first or last (a searchable select's Home/End
//	                       are its query's)
//	Page Up/Down           a page of options
//	Enter, Space           choose the highlighted option and close
//	Esc                    close without choosing
//	Tab                    close; the app moves focus
//	a letter               highlight the first option starting with what was typed
//	                       (a searchable select types it into its query instead)
//
// The pointer: a press on the button opens or closes the list; a press on
// an option (a menu row, a segment, a radio) chooses it, and so does
// releasing on one after pressing the button and dragging to it; hovering a
// menu row highlights it; the wheel over the list scrolls it. While open, a
// press anywhere else closes the list and goes no further (Popup's
// dismissal), nor does its release; the wheel elsewhere is taken too. A
// window losing focus (FocusEvent) closes it, and the event stays the
// app's; a resize leaves it open, anchored under its button. Pass LayoutEvent
// as well, so moving, paging and the wheel follow the solved menu height;
// without it a menu counts as ten rows tall.
func (s *Select) Handle(id string, ev flatte.Event) bool {
	if s.disabled {
		s.Close()
		return false
	}
	switch e := ev.(type) {
	case flatte.KeyEvent:
		return s.handleKey(e)
	case flatte.MouseEvent:
		return s.handleMouse(id, e)
	case flatte.LayoutEvent:
		if s.pop.open {
			// A segmented control that fits again has no popup to own input.
			if s.inline {
				_, wide := e.Rects[id+":track"]
				_, nativeWide := e.PointRects[id+":track"]
				if wide || nativeWide {
					s.Close()
					return false
				}
			}
			_, cells := e.Rects[id+":option"]
			_, points := e.PointRects[id+":option"]
			if cells || points {
				s.list.Adopt(e, id+":option")
				s.measured = true
			}
		}
	case flatte.FocusEvent:
		if !e.Focused {
			s.pop.pressed = false
			s.Close()
		}
	}
	return false
}

// SetInline makes the closed select step its choice with the arrows (a
// segmented control's, a radio group's) rather than open its list; Space
// and Enter then leave the list closed.
func (s *Select) SetInline(on bool) { s.inline = on }

// SetDisabled turns the select off: Handle uses nothing, an open list
// closes, and the layouts draw it disabled.
func (s *Select) SetDisabled(on bool) {
	s.disabled = on
	if on {
		s.pop.pressed = false
		s.Close()
	}
}

// Disabled reports whether SetDisabled turned it off.
func (s Select) Disabled() bool { return s.disabled }

// selectPage is the rows a menu shows at most, and its page until a
// LayoutEvent reports how many fit.
const selectPage = 10

func (s *Select) handleKey(e flatte.KeyEvent) bool {
	if _, ok := typedRune(e); !ok {
		s.typed = typeBuffer{} // type-to-select starts again
	}
	if !s.pop.open {
		return s.closedKey(e)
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
	if to, ok := navTo(e, s.list.Cursor(), len(s.shown), s.list.Height()); ok && (!s.searchable || !lineKey) {
		s.list.Select(to)
		return true
	}
	if s.searchable {
		s.Edit(e)
		return true // an open list has the keyboard
	}
	if r, ok := typedRune(e); ok {
		if i := s.typeAheadFrom(r, s.Highlighted()); i >= 0 {
			s.highlight(i)
		}
	}
	return true // an open list has the keyboard
}

func (s *Select) closedKey(e flatte.KeyEvent) bool {
	if r, ok := typedRune(e); ok && !isSpace(e) {
		i := s.typeAheadFrom(r, s.selected)
		if i >= 0 {
			s.choose(i)
		}
		return i >= 0 // no option by that name: the key is the app's
	}
	if s.inline {
		step := map[flatte.Key]int{flatte.KeyLeft: -1, flatte.KeyUp: -1, flatte.KeyRight: 1, flatte.KeyDown: 1}
		switch {
		case e.Mod != 0:
			return false
		case step[e.Key] != 0:
			s.choose(s.selected + step[e.Key])
		case e.Key == flatte.KeyHome:
			s.choose(0)
		case e.Key == flatte.KeyEnd:
			s.choose(len(s.options) - 1)
		default:
			return false
		}
		return true
	}
	switch {
	case e.Key == flatte.KeyEnter && e.Mod == 0, isSpace(e),
		(e.Key == flatte.KeyUp || e.Key == flatte.KeyDown) && e.Mod&^flatte.ModAlt == 0:
		s.Open()
		return s.pop.open
	}
	return false
}

// choose selects option i (clamped) without opening or closing the list.
func (s *Select) choose(i int) {
	s.selected = min(max(i, 0), max(len(s.options)-1, 0))
	s.filter()
}

// highlight moves the highlight to option i when it is shown.
func (s *Select) highlight(i int) {
	for k, o := range s.shown {
		if o == i {
			s.list.Select(k)
		}
	}
}

func isSpace(e flatte.KeyEvent) bool {
	return e.Key == flatte.KeyCharacter && e.Rune == ' ' && e.Mod&^flatte.ModShift == 0
}

// typeAheadFrom is the option type-to-select picks after from, -1 for none.
func (s *Select) typeAheadFrom(r rune, from int) int {
	return typeAhead(&s.typed, r, from, len(s.options), func(i int) string { return s.options[i] })
}

func (s *Select) handleMouse(id string, e flatte.MouseEvent) bool {
	s.pop.endLost(e)
	i, onOption := s.optionAt(id, e.Target)
	left := e.Button == flatte.MouseLeft
	switch {
	case isWheel(e) && s.pop.open && over(id, e.Target):
		if rows := wheelRows(&s.wheel, e); rows != 0 {
			s.list.ScrollTo(s.list.Offset() + rows)
		}
		return true
	case e.Action == flatte.MousePress && left && e.Target == id:
		s.Toggle()
		s.pop.pressed = true
		return true
	case e.Action == flatte.MousePress && left && onOption:
		s.Select(i)
		s.pop.pressed = true
		return true
	case e.Action == flatte.MouseRelease && s.pop.pressed && onOption && s.pop.open:
		s.Select(i) // pressed on the button, released on an option
		s.pop.pressed = false
		return true
	case e.Action == flatte.MouseMotion && onOption && s.pop.open:
		offset := s.list.Offset()
		s.highlight(i)
		// Hover follows the pointer inside the solved page, without
		// moving the page under it (even before layout is adopted).
		s.list.Scroll(offset - s.list.Offset())
		return true
	case e.Action == flatte.MouseMotion:
		return s.pop.pressed // a drag from a press of ours
	case e.Action == flatte.MousePress && s.pop.open && over(id, e.Target):
		s.pop.pressed = true // the list's own edge: nothing under it
		return true
	}
	if s.pop.dismiss(id, e) {
		s.typed = typeBuffer{}
		return true
	}
	return false
}

// optionAt is the option target names in the select laid out with id: a
// menu row ("id:option:k", k counting the rows shown) or a segment or
// radio ("id:i", i the option).
func (s *Select) optionAt(id, target string) (int, bool) {
	if n, ok := strings.CutPrefix(target, optionPrefix(id)); ok {
		k, err := strconv.Atoi(n)
		if err != nil || k < 0 || k >= len(s.shown) {
			return 0, false
		}
		return s.shown[k], true
	}
	n, ok := strings.CutPrefix(target, id+":")
	if !ok {
		return 0, false
	}
	i, err := strconv.Atoi(n)
	return i, err == nil && i >= 0 && i < len(s.options)
}

// Captures reports whether to route m to this select before other controls.
// It is true while open and for the rest of a gesture the select took.
// Give Handle the closed control's own clicks as well.
func (s Select) Captures(m flatte.MouseEvent) bool { return s.pop.Captures(m) }
