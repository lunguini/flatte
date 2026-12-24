package window

import (
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

func TestAXRoles(t *testing.T) {
	for r, want := range map[layout.AccessRole][2]string{
		layout.AccessButton:   {"AXButton", ""},
		layout.AccessSwitch:   {"AXCheckBox", "AXSwitch"},
		layout.AccessTab:      {"AXRadioButton", "AXTabButton"},
		layout.AccessTextArea: {"AXTextArea", ""},
		layout.AccessRow:      {"AXRow", ""},
		layout.AccessGroup:    {"AXGroup", ""},
	} {
		if role, sub := axRole(r); [2]string{role, sub} != want {
			t.Errorf("%d: %s %s, want %v", r, role, sub, want)
		}
	}
}

// A row with a level is an outline's; one without is a list's.
func TestAXRowsOfATree(t *testing.T) {
	for level, want := range map[int]string{0: "", 1: "AXOutlineRow", 3: "AXOutlineRow"} {
		if role, sub := axRoleOf(layout.AccessNode{Role: layout.AccessRow, Level: level}); role != "AXRow" || sub != want {
			t.Errorf("level %d: %s %q, want AXRow %q", level, role, sub, want)
		}
	}
}

func TestAXCaretCountsUTF16(t *testing.T) {
	n := layout.AccessNode{Role: layout.AccessTextArea, Value: "a😀b", Caret: 5} // after the emoji
	if c, ok := axCaret(n); !ok || c != 3 {
		t.Fatalf("caret %d %v, want 3 (a, then the emoji's two units)", c, ok)
	}
	if _, ok := axCaret(layout.AccessNode{Role: layout.AccessButton}); ok {
		t.Fatal("a button has no caret")
	}
}

// Keys are stable while the tree's shape holds, unique, and do not move
// with elements that come before them under another parent.
func TestAXKeys(t *testing.T) {
	tree := []layout.AccessNode{
		{Role: layout.AccessList, ID: "files", Parent: -1},
		{Role: layout.AccessRow, Parent: 0},
		{Role: layout.AccessRow, Parent: 0},
		{Role: layout.AccessButton, ID: "ok", Parent: -1},
		{Role: layout.AccessButton, ID: "ok", Parent: -1}, // a repeated ID
		{Role: layout.AccessText, Parent: -1},
	}
	keys := axKeys(tree)
	seen := map[string]bool{}
	for _, k := range keys {
		if seen[k] {
			t.Fatalf("duplicate key %q in %q", k, keys)
		}
		seen[k] = true
	}
	more := append([]layout.AccessNode{{Role: layout.AccessText, Parent: -1, Layer: 0}}, tree...)
	for i := range more[1:] {
		if more[i+1].Parent >= 0 {
			more[i+1].Parent++
		}
	}
	moved := axKeys(more)
	if moved[2] != keys[1] || moved[4] != keys[3] {
		t.Errorf("keys moved: %q then %q", keys, moved)
	}
}

func TestAXHitPrefersTheInnermostTopmost(t *testing.T) {
	nodes := []layout.AccessNode{
		{Role: layout.AccessRow, Rect: layout.PointRect{W: 100, H: 20}, Parent: -1},
		{Role: layout.AccessButton, Rect: layout.PointRect{X: 80, W: 20, H: 20}, Parent: 0},
		{Role: layout.AccessButton, Rect: layout.PointRect{X: 50, Y: 10, W: 40, H: 40}, Parent: -1, Layer: 1},
	}
	for _, c := range []struct {
		x, y float64
		want int
	}{{10, 5, 0}, {85, 5, 1}, {85, 15, 2}, {200, 5, -1}} {
		if got := axHit(nodes, c.x, c.y); got != c.want {
			t.Errorf("(%v, %v): %d, want %d", c.x, c.y, got, c.want)
		}
	}
}

// Text's ranges count UTF-16 units: the selection, a substring, and the
// line of an index and its range, its break included.
func TestAXTextRanges(t *testing.T) {
	const text = "a😀b\n\nend"
	n := layout.AccessNode{Role: layout.AccessTextArea, Value: text, Caret: 5, SelStart: 1, SelEnd: 6}
	if at, l, ok := axSelection(n); !ok || at != 1 || l != 3 {
		t.Errorf("selection %d+%d %v, want 1+3", at, l, ok)
	}
	n.SelStart = n.SelEnd
	if at, l, ok := axSelection(n); !ok || at != 3 || l != 0 {
		t.Errorf("caret %d+%d %v, want 3+0", at, l, ok)
	}
	if _, _, ok := axSelection(layout.AccessNode{Role: layout.AccessTextArea, Value: text, Caret: -1}); ok {
		t.Error("a selection with neither caret nor selection")
	}
	if got := axSubstring(text, 1, 3); got != "😀b" {
		t.Errorf("substring %q", got)
	}
	if got := axSubstring(text, 7, ^uint(0)); got != "nd" {
		t.Errorf("substring past the end %q", got)
	}
	for at, want := range map[int]int{0: 0, 4: 0, 5: 1, 6: 2, 99: 2, -1: 0} {
		if got := axLineAt(text, at); got != want {
			t.Errorf("index %d on line %d, want %d", at, got, want)
		}
	}
	for line, want := range map[int][2]int{0: {0, 5}, 1: {5, 1}, 2: {6, 3}} {
		if at, l, ok := axLineRange(text, line); !ok || at != want[0] || l != want[1] {
			t.Errorf("line %d: %d+%d %v, want %v", line, at, l, ok, want)
		}
	}
	if _, _, ok := axLineRange(text, 3); ok {
		t.Error("a line past the last")
	}
	if at, l, ok := axLineRange("a\n", 1); !ok || at != 2 || l != 0 {
		t.Errorf("the empty last line: %d+%d %v", at, l, ok)
	}
}
