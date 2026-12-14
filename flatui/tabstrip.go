package flatui

import (
	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

// TabStrip is a kit.Tabs strip's state: which tab is shown, and a tab
// being dragged to a new place. The app keeps it beside its own tabs (the
// documents), gives it the tabs it lays out (SetTabs), lays the strip out
// with Layout, and applies the TabChange Handle reports: a tab closed or
// moved is the app's to remove or move.
type TabStrip struct {
	Active int

	ids, closes []string // each tab's node ID and close action's ("": none)
	held        bool     // a left press on a tab, to its release
	press       int      // the tab held
	pressX      int
	dragging    bool
	insert      int // where a dragged tab would drop: before tab insert
}

// TabChange is what Handle asks the app to do to its tabs: close tab
// Index (TabClose), or move it to To (TabMove: the index it ends up at).
type TabChange struct {
	Kind      TabChangeKind
	Index, To int
}

// TabChangeKind says what a TabChange is.
type TabChangeKind int

const (
	TabNone TabChangeKind = iota
	TabClose
	TabMove
)

// SetTabs gives the strip the tabs it shows (their IDs and close actions),
// keeping Active on one of them.
func (t *TabStrip) SetTabs(tabs []kit.Tab) {
	t.ids, t.closes = t.ids[:0], t.closes[:0]
	for _, tab := range tabs {
		t.ids, t.closes = append(t.ids, tab.ID), append(t.closes, tab.Close)
	}
	t.Active = min(max(t.Active, 0), max(len(tabs)-1, 0))
	if t.press >= len(tabs) {
		t.held, t.dragging = false, false
	}
}

// Layout is strip (its Tabs those given to SetTabs) with the active tab
// and, while a tab is dragged, the insertion line.
func (t TabStrip) Layout(strip kit.Tabs) layout.Node {
	strip.Active = t.Active
	if t.dragging {
		at := t.insert
		strip.InsertAt = &at
	}
	return strip.Layout()
}

// Handle applies ev to the strip and reports what the app must do to its
// tabs, and whether it used ev. Give it the keys while the strip has
// focus, the app-wide tab keys, and the pointer events on the strip and
// every one while a tab is held; after the app's own.
//
//	←/→, Home/End      the previous or next tab, the first or last (with focus)
//	⇧⌘[ / ⇧⌘], ⌃⇥ / ⌃⇧⇥  the previous or next tab, wrapping (app-wide, as a Mac's)
//	a left press       on a tab shows it; on its close action closes it
//	a middle press     on a tab with a close action closes it
//	a drag             of a tab moves it: the insertion line follows the
//	                   pointer (Layout), the release drops it there
//	Esc                while dragging, puts the tab back
//
// Closing or moving the active tab keeps Active on the tab shown (Handle
// assumes the app applies the change, then calls SetTabs).
func (t *TabStrip) Handle(ev flatte.Event) (TabChange, bool) {
	switch e := ev.(type) {
	case flatte.KeyEvent:
		return TabChange{}, t.handleKey(e)
	case flatte.MouseEvent:
		return t.handleMouse(e)
	}
	return TabChange{}, false
}

func (t *TabStrip) handleKey(e flatte.KeyEvent) bool {
	if t.dragging && e.Key == flatte.KeyEscape {
		t.held, t.dragging = false, false
		return true
	}
	to, ok := tabKey(e, t.Active, len(t.ids))
	if ok {
		t.Active = to
	}
	return ok
}

// tabAt is the tab whose node or close action target is, -1 for none;
// onClose says it was the close action.
func (t *TabStrip) tabAt(target string) (i int, onClose bool) {
	if target == "" {
		return -1, false
	}
	for i := range t.ids {
		if target == t.closes[i] {
			return i, true
		}
		if target == t.ids[i] {
			return i, false
		}
	}
	return -1, false
}

func (t *TabStrip) handleMouse(e flatte.MouseEvent) (TabChange, bool) {
	i, onClose := t.tabAt(e.Target)
	switch {
	case e.Action == flatte.MousePress && e.Button == flatte.MouseLeft && onClose:
		return t.closed(i), true
	case e.Action == flatte.MousePress && e.Button == flatte.MouseMiddle && i >= 0 && t.closes[i] != "":
		return t.closed(i), true
	case e.Action == flatte.MousePress && e.Button == flatte.MouseLeft && i >= 0:
		t.Active, t.held, t.press, t.pressX, t.dragging = i, true, i, e.X, false
		return TabChange{}, true
	case e.Action == flatte.MouseMotion && t.held:
		if !t.dragging {
			if e.X == t.pressX {
				return TabChange{}, true
			}
			t.dragging, t.insert = true, t.press
		}
		if i >= 0 {
			t.insert = i
			if e.X >= e.TargetRect.X+e.TargetRect.W/2 {
				t.insert = i + 1
			}
		}
		return TabChange{}, true
	case e.Action == flatte.MouseRelease && t.held:
		from, dragged := t.press, t.dragging
		t.held, t.dragging = false, false
		if !dragged || e.Cancel {
			return TabChange{}, true
		}
		to := t.insert
		if to > from {
			to--
		}
		if to == from {
			return TabChange{}, true
		}
		switch {
		case t.Active == from:
			t.Active = to
		case from < t.Active && to >= t.Active:
			t.Active--
		case from > t.Active && to <= t.Active:
			t.Active++
		}
		return TabChange{Kind: TabMove, Index: from, To: to}, true
	}
	return TabChange{}, false
}

// closed reports tab i closed, keeping Active on the tab shown (its
// neighbour, when it was the one closed).
func (t *TabStrip) closed(i int) TabChange {
	if i < t.Active || i == t.Active && t.Active == len(t.ids)-1 {
		t.Active = max(t.Active-1, 0)
	}
	t.held, t.dragging = false, false
	return TabChange{Kind: TabClose, Index: i}
}
