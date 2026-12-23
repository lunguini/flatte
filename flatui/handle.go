package flatui

import (
	"strconv"
	"strings"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// Handle applies ev to the list laid out with id (Rows(id, …) in a Col
// with that ID, and Bar(id) beside it if it has one) and reports whether
// it used it. It is a native list's behaviour: give it the keys while the
// list has focus and the pointer events that target it, after the app's
// own (Enter to open an item, say).
//
//	↑/↓               the previous or next item, kept in view
//	Home/End, ⌘↑/⌘↓   the first or last
//	Page Up/Down      a page (Height rows)
//	a letter          the first item whose Label starts with what was typed
//	                  (a second of letters makes a prefix; the same letter
//	                  again steps through its items)
//	a left press      on a row selects it
//	the wheel         over the list scrolls it, leaving the selection
//	the scroll bar    a press or drag on Bar(id) scrolls to it
//
// With SetMultiple(true), a selection set, as a native list's:
//
//	⇧ with a move     extends the selection from its anchor
//	⇧-click           selects from the anchor to the row
//	⌘-click           adds or removes the row (and moves the anchor to it)
//	⌘A                selects every item
func (l *List) Handle(id string, ev flatte.Event) bool {
	switch e := ev.(type) {
	case flatte.KeyEvent:
		return l.handleKey(e)
	case flatte.MouseEvent:
		if !over(id, e.Target) && !l.bar.on {
			return false
		}
		if to, used := l.bar.handle(id, e, l.Bar(id)); used {
			l.ScrollTo(to)
			return true
		}
		if isWheel(e) {
			l.Scroll(wheelRows(&l.wheel, e))
			return true
		}
		if e.Action == flatte.MousePress && e.Button == flatte.MouseLeft {
			if i, err := strconv.Atoi(strings.TrimPrefix(e.Target, id+":")); err == nil && e.Target != id && i >= 0 && i < l.count {
				l.click(i, e.Mod)
				return true
			}
		}
	}
	return false
}

func (l *List) handleKey(e flatte.KeyEvent) bool {
	if r, ok := typedRune(e); ok && l.Label != nil {
		if i := typeAhead(&l.typed, r, l.cursor, l.count, l.Label); i >= 0 {
			l.Select(i)
		}
		return true
	}
	l.typed = typeBuffer{}
	if l.multi && e.Key == flatte.KeyCharacter && e.Mod == flatte.ModSuper && e.Rune|0x20 == 'a' {
		l.SelectAll()
		return true
	}
	extend := l.multi && e.Mod&flatte.ModShift != 0
	plain := e
	if extend {
		plain.Mod &^= flatte.ModShift
	}
	to, ok := navTo(plain, l.cursor, l.count, l.height)
	switch {
	case !ok:
		return false
	case extend:
		l.cursor = to
		l.clamp(true)
		l.selectRange(l.anchor, to)
	default:
		l.Select(to)
	}
	return true
}

// click is a left press on row i, with mod's ⇧ or ⌘ in a multiple list.
func (l *List) click(i int, mod flatte.Mod) {
	switch {
	case l.multi && mod&flatte.ModShift != 0:
		l.cursor = i
		l.clamp(true)
		l.selectRange(l.anchor, i)
	case l.multi && mod&flatte.ModSuper != 0:
		l.cursor, l.anchor = i, i
		l.clamp(true)
		if l.chosen[i] {
			delete(l.chosen, i)
		} else {
			l.chosen[i] = true
		}
	default:
		l.Select(i)
	}
}

// barDrag is a scroll bar held by the pointer: from a left press on it to
// the release, wherever the pointer goes.
type barDrag struct {
	on   bool
	rect layout.Rect
}

// handle takes the pointer events of a scroll bar laid out as id+":bar":
// a press on it or a drag that began there asks for the offset under the
// pointer (bar's OffsetAt); used is false for others.
func (d *barDrag) handle(id string, e flatte.MouseEvent, bar layout.ScrollBar) (offset int, used bool) {
	switch {
	case e.Action == flatte.MousePress && e.Button == flatte.MouseLeft && e.Target == id+barSuffix:
		d.on, d.rect = true, e.TargetRect
	case d.on && e.Action == flatte.MouseRelease:
		d.on = false
		return bar.Offset, true
	case d.on && e.Action == flatte.MouseMotion:
	default:
		return bar.Offset, false
	}
	return bar.OffsetAt(e.Y-d.rect.Y, d.rect.H), true
}

// barSuffix names a widget's scroll bar (Bar): its ID plus this.
const barSuffix = ":bar"

// over reports whether target is the widget laid out with id or one of
// its parts ("id:…").
func over(id, target string) bool {
	return target == id || strings.HasPrefix(target, id+":")
}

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
//	a letter          the first row whose label starts with what was typed
//	                  (typed within a second; the same letter again steps)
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
	t.typed = typeBuffer{}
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
//	the scroll bar    a press or drag on Bar(id) scrolls to it
func (v *Viewport) Handle(id string, ev flatte.Event) bool {
	switch e := ev.(type) {
	case flatte.KeyEvent:
		to, ok := navTo(e, v.offset, v.maxOffset()+1, v.height)
		if ok {
			v.scrollTo(to)
		}
		return ok
	case flatte.MouseEvent:
		if to, used := v.bar.handle(id, e, v.Bar(id)); used {
			v.scrollTo(to)
			return true
		}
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

// Bar is the viewport's scroll bar, ID id+":bar", for Handle to drag: lay
// it out beside the viewport laid out with id.
func (v Viewport) Bar(id string) layout.ScrollBar {
	return layout.ScrollBar{NodeBase: layout.NodeBase{ID: id + barSuffix}, Offset: v.offset, Visible: v.height, Total: v.TotalLines()}
}

// Handle applies ev to the table laid out with id (Rows(id, …)) as
// List.Handle does, typing to select by its first column.
func (t *Table) Handle(id string, ev flatte.Event) bool {
	t.list.Label = func(i int) string {
		if i < len(t.rows) && len(t.rows[i]) > 0 {
			return t.rows[i][0]
		}
		return ""
	}
	defer func() { t.list.Label = nil }()
	return t.list.Handle(id, ev)
}

// SetMultiple, Selection and Bar are the table's List's.
func (t *Table) SetMultiple(on bool)           { t.list.SetMultiple(on) }
func (t Table) Selection() []int               { return t.list.Selection() }
func (t Table) Bar(id string) layout.ScrollBar { return t.list.Bar(id) }

// Handle applies ev to the tab strip (WithID's ID) and reports whether
// it used it: give it the keys while it has focus, the app-wide tab keys,
// and the pointer events on it, after the app's own.
//
//	←/→                the previous or next tab (with focus)
//	Home/End           the first or last (with focus)
//	⇧⌘[ / ⇧⌘], ⌃⇥ / ⌃⇧⇥  the previous or next tab, wrapping (app-wide, as a Mac's)
//	a left press       on a tab shows it
func (t *TabBar) Handle(ev flatte.Event) bool {
	switch e := ev.(type) {
	case flatte.KeyEvent:
		return t.handleKey(e)
	case flatte.MouseEvent:
		if t.id == "" || e.Action != flatte.MousePress || e.Button != flatte.MouseLeft {
			return false
		}
		for i, item := range t.Items {
			if e.Target == t.tabID(item.ID) {
				t.active = i
				return true
			}
		}
	}
	return false
}

func (t *TabBar) handleKey(e flatte.KeyEvent) bool {
	to, ok := tabKey(e, t.active, len(t.Items))
	if ok {
		t.active = to
	}
	return ok
}

// tabKey is the tab a key shows in a strip of n tabs showing active: ←/→
// and Home/End (stopping at the ends), ⇧⌘[ / ⇧⌘] and ⌃⇧⇥ / ⌃⇥ (wrapping).
func tabKey(e flatte.KeyEvent, active, n int) (int, bool) {
	if n == 0 {
		return active, false
	}
	shiftCmd := flatte.ModShift | flatte.ModSuper
	switch {
	case e.Key == flatte.KeyCharacter && e.Mod == shiftCmd && (e.Rune == '[' || e.Rune == '{'),
		e.Key == flatte.KeyTab && e.Mod == flatte.ModCtrl|flatte.ModShift:
		return (active + n - 1) % n, true
	case e.Key == flatte.KeyCharacter && e.Mod == shiftCmd && (e.Rune == ']' || e.Rune == '}'),
		e.Key == flatte.KeyTab && e.Mod == flatte.ModCtrl:
		return (active + 1) % n, true
	case e.Mod != 0:
		return active, false
	case e.Key == flatte.KeyLeft:
		return max(active-1, 0), true
	case e.Key == flatte.KeyRight:
		return min(active+1, n-1), true
	case e.Key == flatte.KeyHome:
		return 0, true
	case e.Key == flatte.KeyEnd:
		return n - 1, true
	}
	return active, false
}

// Handle applies a key to the paginator while it has focus and reports
// whether it used it.
//
//	←/→, Page Up/Down   the previous or next page
//	Home/End            the first or last
func (p *Paginator) Handle(ev flatte.Event) bool {
	e, ok := ev.(flatte.KeyEvent)
	if !ok || e.Mod != 0 {
		return false
	}
	switch e.Key {
	case flatte.KeyLeft, flatte.KeyPageUp:
		p.PrevPage()
	case flatte.KeyRight, flatte.KeyPageDown:
		p.NextPage()
	case flatte.KeyHome:
		p.SelectPage(0)
	case flatte.KeyEnd:
		p.SelectPage(p.Pages() - 1)
	default:
		return false
	}
	return true
}
