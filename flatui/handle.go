package flatui

import (
	"strconv"
	"strings"

	"github.com/lunguini/flatte"
)

// Handle applies ev to the list laid out with id (Rows(id, …) in a Col
// with that ID) and reports whether it used it. It is a native list's
// behaviour: give it the keys while the list has focus and the pointer
// events that target it, after the app's own (Enter to open an item, say).
//
//	↑/↓               the previous or next item, kept in view
//	Home/End, ⌘↑/⌘↓   the first or last
//	Page Up/Down      a page (Height rows)
//	a left press      on a row selects it
//	the wheel         over the list scrolls it, leaving the selection
func (l *List) Handle(id string, ev flatte.Event) bool {
	switch e := ev.(type) {
	case flatte.KeyEvent:
		to, ok := navTo(e, l.cursor, l.count, l.height)
		if ok {
			l.Select(to)
		}
		return ok
	case flatte.MouseEvent:
		if !over(id, e.Target) {
			return false
		}
		if isWheel(e) {
			l.Scroll(wheelRows(&l.wheel, e))
			return true
		}
		if e.Action == flatte.MousePress && e.Button == flatte.MouseLeft {
			if i, err := strconv.Atoi(strings.TrimPrefix(e.Target, id+":")); err == nil && e.Target != id {
				l.Select(i)
				return true
			}
		}
	}
	return false
}

// over reports whether target is the widget laid out with id or one of
// its parts ("id:…").
func over(id, target string) bool {
	return target == id || strings.HasPrefix(target, id+":")
}

// Handle applies ev to the table laid out with id (Rows(id, …)) as
// List.Handle does: ↑/↓, Home/End, ⌘↑/⌘↓, Page Up/Down, a press on a row,
// and the wheel.
func (t *Table) Handle(id string, ev flatte.Event) bool { return t.list.Handle(id, ev) }

// Handle applies ev to the tree laid out with id (Rows(id, …) in a Col
// with that ID) and reports whether it used it. It is a native outline's
// behaviour: give it the keys while the tree has focus and the pointer
// events that target it, after the app's own (Enter to open a file, say).
//
//	↑/↓               the previous or next row, kept in view
//	Home/End, ⌘↑/⌘↓   the first or last
//	Page Up/Down      a page
//	→                 expands a folder; on an open one, its first child
//	←                 collapses an open folder; elsewhere, its parent
//	a letter          the next row whose label starts with what was typed
//	a left press      on a row selects it; a double click toggles a folder
//	the wheel         over the tree scrolls it, leaving the cursor
func (t *Tree) Handle(id string, ev flatte.Event) bool {
	switch e := ev.(type) {
	case flatte.KeyEvent:
		return t.handleKey(e)
	case flatte.MouseEvent:
		if !over(id, e.Target) {
			return false
		}
		if isWheel(e) {
			t.Scroll(wheelRows(&t.wheel, e))
			return true
		}
		node, ok := strings.CutPrefix(e.Target, id+":")
		if !ok || e.Action != flatte.MousePress || e.Button != flatte.MouseLeft {
			return false
		}
		for i, r := range t.VisibleRows() {
			if r.ID == node {
				t.SelectVisible(i)
				if e.Clicks == 2 {
					t.Toggle(node)
				}
				return true
			}
		}
	}
	return false
}

func (t *Tree) handleKey(e flatte.KeyEvent) bool {
	rows := t.VisibleRows()
	if r, ok := typedRune(e); ok {
		if i := typeAhead(&t.typed, r, t.cursor, len(rows), func(i int) string { return rows[i].Label }); i >= 0 {
			t.SelectVisible(i)
		}
		return true
	}
	t.typed = ""
	if to, ok := navTo(e, t.cursor, len(rows), t.height); ok {
		t.SelectVisible(to)
		return true
	}
	if len(rows) == 0 || e.Mod != 0 || (e.Key != flatte.KeyLeft && e.Key != flatte.KeyRight) {
		return false
	}
	at := min(max(t.cursor, 0), len(rows)-1)
	row := rows[at]
	switch {
	case e.Key == flatte.KeyRight && row.Expandable && !row.Expanded:
		t.Toggle(row.ID)
	case e.Key == flatte.KeyRight && row.Expanded:
		t.SelectVisible(at + 1)
	case e.Key == flatte.KeyLeft && row.Expanded:
		t.Toggle(row.ID)
	case e.Key == flatte.KeyLeft:
		for i := at - 1; i >= 0; i-- { // the parent: the row above, less deep
			if rows[i].Depth < row.Depth {
				t.SelectVisible(i)
				break
			}
		}
	}
	return true
}

// Handle applies ev to the viewport laid out with id (Adopt's) and
// reports whether it used it: a native scroll view's keys while it has
// focus, and the wheel over it.
//
//	↑/↓               a line
//	Page Up/Down      a page
//	Home/End, ⌘↑/⌘↓   the top or bottom
//	the wheel         over the viewport scrolls it
func (v *Viewport) Handle(id string, ev flatte.Event) bool {
	switch e := ev.(type) {
	case flatte.KeyEvent:
		to, ok := navTo(e, v.offset, v.maxOffset()+1, v.height)
		if ok {
			v.scrollTo(to)
		}
		return ok
	case flatte.MouseEvent:
		if !isWheel(e) || !over(id, e.Target) {
			return false
		}
		if n := wheelRows(&v.wheel, e); n > 0 {
			v.LineDown(n)
		} else if n < 0 {
			v.LineUp(-n)
		}
		return true
	}
	return false
}
