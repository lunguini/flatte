package flatui

import (
	"strconv"
	"strings"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

// Select is a dropdown: a choice among options, shown as a button, whose
// list opens under it. The app owns it (like List): it holds the options,
// the selected one, whether the list is open, and the highlighted option
// while it is. Handle gives it a native pop-up button's behaviour (keys,
// clicks, hover, click outside); Open, MoveUp, Confirm and the rest are
// there for an app that wires its own.
//
// A searchable select (SetSearchable) opens with a query field over its
// options: typing (Edit) filters them, and the highlight, Confirm and
// clicks work on the options shown.
type Select struct {
	options    []string
	selected   int
	list       List // over shown
	searchable bool
	query      TextField
	shown      []int      // the options the query matches, in order
	typed      typeBuffer // type-to-select's prefix so far
	pop        Popup      // whether the list is open, and its dismissal
	wheel      float64
	measured   bool // a menu viewport has reported its height (else selectPage)
	inline     bool // the arrows step the closed choice (SetInline)
	disabled   bool
}

// SetOptions sets the choices, keeping the selection in range.
func (s *Select) SetOptions(options []string) {
	s.options = options
	s.selected = min(s.selected, max(len(options)-1, 0))
	s.filter()
}

// SetSearchable turns the query field on or off.
func (s *Select) SetSearchable(on bool) {
	s.searchable = on
	s.query = TextField{}
	s.filter()
}

// Query is the search typed so far; Shown the indexes of the options it
// matches (every option without one).
func (s Select) Query() string { return s.query.Value }
func (s Select) Shown() []int  { return s.shown }

// Edit types key into the query while a searchable select is open, and
// filters the options; it reports whether the key was the select's.
func (s *Select) Edit(key flatte.KeyEvent) bool {
	if !s.pop.open || !s.searchable || !s.query.Edit(key) {
		return false
	}
	s.filter()
	return true
}

// filter sets shown to the options matching the query (case-blind,
// anywhere in the name) and keeps the highlight on the selection when it
// is among them, else on the first.
func (s *Select) filter() {
	q := strings.ToLower(strings.TrimSpace(s.query.Value))
	s.shown = s.shown[:0]
	for i, o := range s.options {
		if q == "" || strings.Contains(strings.ToLower(o), q) {
			s.shown = append(s.shown, i)
		}
	}
	s.list.SetCount(len(s.shown))
	if !s.measured {
		s.list.SetHeight(selectPage)
	}
	at := 0
	for k, i := range s.shown {
		if i == s.selected {
			at = k
		}
	}
	s.list.Select(at)
}

// Options are the choices.
func (s Select) Options() []string { return s.options }

// Selected is the selected option's index (-1 after ClearSelection); Value its text ("" with none).
func (s Select) Selected() int { return s.selected }

func (s Select) Value() string {
	if s.selected >= 0 && s.selected < len(s.options) {
		return s.options[s.selected]
	}
	return ""
}

// ClearSelection closes the list and leaves no option chosen, even when
// SetOptions replaces the options. Opening highlights the first option
// without choosing it. Confirm or Select makes a choice again.
func (s *Select) ClearSelection() {
	s.Close()
	s.selected = -1
}

// Select chooses option i (clamped) and closes the list.
func (s *Select) Select(i int) {
	s.selected = min(max(i, 0), max(len(s.options)-1, 0))
	s.pop.open, s.typed = false, typeBuffer{}
}

// IsOpen reports whether the list is open; Highlighted is the option
// highlighted in it (an index into Options; -1 when none is shown).
func (s Select) IsOpen() bool { return s.pop.open }
func (s Select) Highlighted() int {
	if c := s.list.Cursor(); c >= 0 && c < len(s.shown) {
		return s.shown[c]
	}
	return -1
}

// Open shows the list with the selected option highlighted; Close hides it
// without choosing; Toggle does whichever applies.
func (s *Select) Open() {
	s.pop.Open()
	s.pop.open = len(s.options) > 0
	s.query = TextField{} // a fresh search each time
	s.measured, s.wheel = false, 0
	s.typed = typeBuffer{}
	s.filter()
}

func (s *Select) Close() { s.pop.open, s.typed = false, typeBuffer{} }

func (s *Select) Toggle() {
	if s.pop.open {
		s.Close()
		return
	}
	s.Open()
}

// MoveUp and MoveDown move the highlight while the list is open.
func (s *Select) MoveUp()   { s.list.MoveUp() }
func (s *Select) MoveDown() { s.list.MoveDown() }

// Confirm chooses the highlighted option and closes the list; with no
// option shown (a search matching none) the list stays open.
func (s *Select) Confirm() {
	if i := s.Highlighted(); s.pop.open && i >= 0 {
		s.Select(i)
	}
}

// Click handles a click whose target is the select laid out with id: on the
// button it toggles the list, on an option it chooses it. It reports
// whether the target was the select's.
func (s *Select) Click(target, id string) bool {
	if target == id {
		s.Toggle()
		return true
	}
	if n, ok := strings.CutPrefix(target, optionPrefix(id)); ok {
		if k, err := strconv.Atoi(n); err == nil && k >= 0 && k < len(s.shown) {
			s.Select(s.shown[k]) // rows are the shown options
			return true
		}
	}
	return false
}

func optionPrefix(id string) string { return id + ":option:" }

// A searchable select's menu width: points in a window, cells in a
// terminal.
const (
	searchMenuPoints = 220
	searchMenuCells  = 26
)

// Layout returns the select as a Button with ID id showing the value and a
// disclosure mark ("[ English ▾ ]" in the terminal), and — while open — its
// list as a bordered overlay anchored under the button, whose rows have IDs
// "id:option:i" (the highlighted one marked "> " and Selected, the chosen
// one bold; i counts the rows shown). A searchable select's popup starts
// with its query, an Input with ID "id:search". Click maps clicks on
// either.
func (s Select) Layout(id string, focused bool) layout.Node {
	return s.LayoutWithButton(layout.Button{NodeBase: layout.NodeBase{ID: id}, Focused: focused})
}

// LayoutWithButton renders the dropdown using button's geometry, style,
// focus and other presentation fields. Its ID identifies both the trigger
// and the anchored popup (and is the id passed to Click). An empty Label
// uses the current value and its menu mark (Button.Chevron: down, up
// while open). The supplied button is copied.
func (s Select) LayoutWithButton(button layout.Button) layout.Node {
	return s.layoutWithButton(button, false)
}

func (s Select) layoutWithButton(button layout.Button, segmented bool) layout.Node {
	id := button.ID
	button.Disabled = button.Disabled || s.disabled
	if !s.pop.open || button.Disabled {
		if button.Label == "" {
			button.Label, button.Chevron = s.Value(), layout.IconChevronDown
		}
		return button
	}
	// Open, the menu has the keyboard (its query, its highlight): the
	// trigger shows it is open, its mark turned up, and no focus ring, so
	// one ring shows.
	if button.Label == "" {
		button.Label, button.Chevron = s.Value(), layout.IconChevronUp
	}
	button.Focused = false
	// Build the whole list for intrinsic width and clip it inside the
	// popup: the solver knows the available height in either backend.
	all := s.list
	all.SetHeight(len(s.shown))
	rows := all.Rows(strings.TrimSuffix(optionPrefix(id), ":"), func(i int, highlighted bool) layout.Node {
		// A window marks the chosen option with a check (the row's
		// selection fill is the highlight); a terminal, which draws no
		// fill, marks the highlight ">" and the choice with a check.
		o := s.shown[i]
		marker := layout.Icon{Name: layout.IconBlank, Text: "  "}
		if highlighted {
			marker.Text = "> "
		}
		if o == s.selected {
			marker.Name = layout.IconCheck
			marker.Text = "✓" + marker.Text
		} else {
			marker.Text = " " + marker.Text
		}
		// Center the mark in the whole space from the fill edge to the label.
		marker.W = layout.MenuRowSize().Cells(3)
		// A menu's row: its height the design's (layout.MenuRowSize), as
		// every popover's rows are.
		row := layout.Row{NodeBase: layout.NodeBase{H: layout.MenuRowSize(), NoPadding: true}, Align: layout.AlignCenter, Children: []layout.Node{
			marker, layout.Label{Text: s.options[o], Truncate: true},
			&layout.Spacer{NodeBase: layout.NodeBase{W: layout.ControlInsetSize().Cells(0)}},
		}}
		if segmented {
			// Segmented's option IDs are also used by its wide layout.
			row.ID = kit.OptionID(id, o)
		}
		return row
	})
	// The popover recipe (kit.Popover), as every menu's: a raised panel,
	// its rows a step in from its edges, the query bare at its top over a
	// hairline, the panel being the field.
	offset := s.list.Offset()
	if !s.measured && s.list.Cursor() == len(s.shown)-1 {
		// Nobody said how much of the menu fits: past the end, which the
		// solver clamps, the last option shows however little does.
		offset = len(s.shown)
	}
	scroll := layout.Scroll{
		NodeBase: layout.NodeBase{ID: id + ":option", NoPadding: true},
		OffsetY:  offset, OffsetUnit: layout.MenuRowSize(),
		MaxH: layout.Points(300).Cells(selectPage), Child: rows,
	}
	menu := kit.Popover{ID: id + ":menu", Anchor: id, List: scroll}
	if s.searchable {
		// Room for a query beside the longest names: a menu no wider than
		// its trigger reads as part of the form under it.
		menu.Width = layout.Points(searchMenuPoints).Cells(searchMenuCells)
		in := s.query.Layout(id+":search", true)
		in.Placeholder, in.W = "Search", layout.Grow(1)
		menu.Field, menu.FieldIcon = in, layout.IconSearch
		if len(s.shown) == 0 {
			menu.List, menu.Empty = nil, "No matches"
		}
	}
	return layout.Row{Children: []layout.Node{button, menu.Layout()}}
}

// LayoutSegmented lays the select out as seg (a kit.Segmented: its ID,
// Tooltip and Focused are the caller's), its options, choice, menu and
// highlight the select's: side by side while they fit, else a pop-up
// button. Option i's ID is "id:i" (kit.OptionID), which Handle takes; the
// pop-up button's is id, the side-by-side track's "id:track".
// Give the select SetInline(true), so the arrows step it.
func (s Select) LayoutSegmented(seg kit.Segmented) layout.Node {
	seg.Options, seg.Selected = s.options, s.selected
	seg.Disabled = seg.Disabled || s.disabled
	seg.Open = false // use the Select's menu in the narrow layout
	node := seg.Layout()
	// The side-by-side track takes "id:track", so a press on its rim
	// (between segments) is no press on the pop-up button, which keeps id.
	if fit, ok := node.(layout.Fit); ok {
		if row, ok := fit.Preferred.(layout.Row); ok {
			row.ID = seg.ID + ":track"
			fit.Preferred = row
			if button, ok := fit.Fallback.(layout.Button); ok && !seg.Disabled {
				if s.pop.open {
					button.Chevron = layout.IconChevronUp
				}
				fit.Fallback = s.layoutWithButton(button, true)
			}
			return fit
		}
	}
	return node
}

// LayoutRadios lays the select out as a radio group ("id:group"), a step
// apart: a row (column with vertical) of layout.Toggle radios whose IDs
// are "id:i", which Handle takes; focused rings the chosen one. Give the
// select SetInline(true), so the arrows step it.
func (s Select) LayoutRadios(id string, focused, vertical bool) layout.Node {
	kids := make([]layout.Node, len(s.options))
	for i, o := range s.options {
		kids[i] = layout.Toggle{NodeBase: layout.NodeBase{ID: kit.OptionID(id, i)}, Kind: layout.ToggleRadio, Label: o,
			Checked: i == s.selected, Focused: focused && i == s.selected, Disabled: s.disabled}
	}
	base := layout.NodeBase{ID: id + ":group", Gap: 2, NoPadding: true, Access: layout.Access{Role: layout.AccessGroup}}
	if vertical {
		base.Gap = 0
		return layout.Col{NodeBase: base, Children: kids}
	}
	return layout.Row{NodeBase: base, Children: kids}
}
