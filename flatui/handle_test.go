package flatui

import (
	"testing"

	"github.com/lunguini/flatte"
)

func key(k flatte.Key, mod flatte.Mod) flatte.KeyEvent { return flatte.KeyEvent{Key: k, Mod: mod} }

func pressOn(target string, clicks int) flatte.MouseEvent {
	return flatte.MouseEvent{Target: target, Button: flatte.MouseLeft, Action: flatte.MousePress, Clicks: clicks}
}

func wheelOn(target string, lines float64) flatte.MouseEvent {
	return flatte.MouseEvent{Target: target, Scroll: lines}
}

// A list's Handle: the native keys move the selection, kept in view; a
// press on a row selects it; the wheel scrolls; others are the app's.
func TestListHandle(t *testing.T) {
	var l List
	l.SetCount(30)
	l.SetHeight(5)
	steps := []struct {
		ev          flatte.Event
		cursor, top int
		used        bool
	}{
		{key(flatte.KeyDown, 0), 1, 0, true},
		{key(flatte.KeyPageDown, 0), 6, 2, true},
		{key(flatte.KeyEnd, 0), 29, 25, true},
		{key(flatte.KeyUp, flatte.ModSuper), 0, 0, true},
		{key(flatte.KeyDown, flatte.ModSuper), 29, 25, true},
		{key(flatte.KeyHome, 0), 0, 0, true},
		{pressOn("files:3", 1), 3, 0, true},
		{wheelOn("files:2", 0.5), 3, 0, true}, // half a row: not yet
		{wheelOn("files", 2.5), 3, 3, true},
		{wheelOn("other", 3), 3, 3, false},
		{key(flatte.KeyEnter, 0), 3, 3, false},
		{key(flatte.KeyLeft, 0), 3, 3, false},
		{key(flatte.KeyDown, flatte.ModShift), 3, 3, false},
	}
	for i, s := range steps {
		used := l.Handle("files", s.ev)
		if used != s.used || l.Cursor() != s.cursor || l.Offset() != s.top {
			t.Fatalf("step %d %+v: used %v cursor %d top %d, want %v %d %d", i, s.ev, used, l.Cursor(), l.Offset(), s.used, s.cursor, s.top)
		}
	}
	var tb Table
	tb.SetRows([][]string{{"a"}, {"b"}, {"c"}})
	tb.SetHeight(3)
	if !tb.Handle("t", key(flatte.KeyEnd, 0)) || tb.Cursor() != 2 || !tb.Handle("t", pressOn("t:1", 1)) || tb.Cursor() != 1 {
		t.Fatalf("table cursor %d", tb.Cursor())
	}
}

// A tree's Handle: → opens a folder then enters it, ← closes it then goes
// to the parent, typing picks by label, a double click toggles a folder.
func TestTreeHandle(t *testing.T) {
	tr := NewTree([]TreeNode{
		{ID: "cmd", Label: "cmd", Children: []TreeNode{{ID: "cmd/a", Label: "app.go"}, {ID: "cmd/m", Label: "main.go"}}},
		{ID: "doc", Label: "docs", Children: []TreeNode{{ID: "doc/r", Label: "readme"}}},
		{ID: "go", Label: "go.mod"},
	})
	tr.SetHeight(10)
	expect := func(step, id string) {
		t.Helper()
		if got := tr.CursorID(); got != id {
			t.Fatalf("%s: cursor %q, want %q", step, got, id)
		}
	}
	tr.Handle("t", key(flatte.KeyRight, 0))
	if len(tr.VisibleRows()) != 5 {
		t.Fatalf("→ did not open cmd: %d rows", len(tr.VisibleRows()))
	}
	expect("→ opens", "cmd")
	tr.Handle("t", key(flatte.KeyRight, 0))
	expect("→ enters", "cmd/a")
	tr.Handle("t", key(flatte.KeyDown, 0))
	tr.Handle("t", key(flatte.KeyLeft, 0))
	expect("← to the parent", "cmd")
	tr.Handle("t", key(flatte.KeyLeft, 0))
	if len(tr.VisibleRows()) != 3 {
		t.Fatalf("← did not close cmd")
	}
	tr.Handle("t", flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'g'})
	expect("g", "go")
	tr.Handle("t", flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'd'})
	expect("d", "doc")
	tr.Handle("t", key(flatte.KeyEnd, 0))
	expect("End", "go")
	if !tr.Handle("t", pressOn("t:doc", 2)) || len(tr.VisibleRows()) != 4 {
		t.Fatalf("a double click did not open docs")
	}
	expect("double click", "doc")
	if tr.Handle("t", pressOn("x:doc", 1)) || tr.Handle("t", key(flatte.KeyEnter, 0)) {
		t.Fatal("took a foreign press or Enter")
	}
}

// A viewport's Handle scrolls by line, page, and to either end, and with
// the wheel over it.
func TestViewportHandle(t *testing.T) {
	var v Viewport
	lines := make([]string, 50)
	v.SetLines(lines)
	v.SetSize(10, 10)
	for i, s := range []struct {
		ev  flatte.Event
		top int
	}{
		{key(flatte.KeyDown, 0), 1},
		{key(flatte.KeyPageDown, 0), 11},
		{key(flatte.KeyEnd, 0), 40},
		{key(flatte.KeyUp, flatte.ModSuper), 0},
		{wheelOn("view", 3), 3},
		{wheelOn("view:content", -1), 2},
	} {
		if !v.Handle("view", s.ev) || v.Offset() != s.top {
			t.Fatalf("step %d: top %d, want %d", i, v.Offset(), s.top)
		}
	}
	if v.Handle("view", wheelOn("elsewhere", 1)) {
		t.Fatal("took a foreign wheel")
	}
}
