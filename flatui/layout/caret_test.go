package layout

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/rivo/uniseg"
)

// boundaries are the grapheme-cluster boundaries of s, as byte offsets.
func boundaries(s string) []int {
	out := []int{0}
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		_, to := g.Positions()
		out = append(out, to)
	}
	return out
}

// TestCaretAtRoundTripsTheCursor: for every caret position, the cursor
// cell the Input reports maps back to that offset through CaretAt —
// single-line and multi-line, wrapped or not, scrolled.
func TestCaretAtRoundTripsTheCursor(t *testing.T) {
	pieces := []string{"ab", " ", "cd", "界", "é", "🙂", "\n", "xyz "}
	for seed := range 300 {
		rng := rand.New(rand.NewPCG(uint64(seed), 3))
		var b strings.Builder
		for range rng.IntN(30) {
			b.WriteString(pieces[rng.IntN(len(pieces))])
		}
		multi := rng.IntN(3) > 0
		value := b.String()
		if !multi {
			value = strings.ReplaceAll(value, "\n", "")
		}
		w, h := 2+rng.IntN(10), 1+rng.IntN(5)
		if !multi {
			h = 1
		}
		wrap, offY := rng.IntN(2) == 0, rng.IntN(4)
		for _, at := range boundaries(value) {
			in := Input{NodeBase: NodeBase{ID: "in", W: Fixed(w), H: Fixed(h)}, Value: value, Caret: at, Focused: true,
				Multiline: multi, Wrap: wrap, OffsetY: offY}
			c := Compose(Col{Children: []Node{in}}, w, h)
			x, y, ok := c.Cursor()
			if !ok {
				continue // a cursor past a full row's end, outside the frame
			}
			got, ok := c.CaretAt(x, y)
			if !ok || got != at {
				t.Fatalf("seed %d (%dx%d multi=%v wrap=%v %q): caret %d at cell %d,%d maps back to %d (%v)",
					seed, w, h, multi, wrap, value, at, x, y, got, ok)
			}
		}
	}
}

func TestCaretAtClampsAndMisses(t *testing.T) {
	root := Col{Children: []Node{
		Label{Text: "name:"},
		Input{NodeBase: NodeBase{ID: "in", H: Fixed(2)}, Value: "ab\ncdef", Multiline: true},
		Label{NodeBase: NodeBase{ID: "label"}, Text: "x"},
	}}
	c := Compose(root, 10, 5)
	for _, tc := range []struct{ x, y, want int }{
		{0, 1, 0}, {1, 1, 1}, {9, 1, 2}, // past "ab": its end
		{2, 2, 5}, {9, 2, 7},
	} {
		if got, ok := c.CaretAt(tc.x, tc.y); !ok || got != tc.want {
			t.Errorf("CaretAt(%d, %d) = %d %v, want %d", tc.x, tc.y, got, ok, tc.want)
		}
	}
	if _, ok := c.CaretAt(0, 3); ok {
		t.Error("CaretAt over a Label reports a caret")
	}
	if _, ok := c.CaretAt(0, 0); ok {
		t.Error("CaretAt over an unID'd node reports a caret")
	}
}

// A drag that leaves an Input reaches into the text scrolled out of view on
// that side, so the widget following it scrolls.
func TestCaretInReachesPastTheEdges(t *testing.T) {
	area := Input{NodeBase: NodeBase{ID: "in", W: Fixed(4), H: Fixed(2)}, Value: "aa\nbb\ncc\ndd", Multiline: true, Caret: 3, Focused: true, OffsetY: 1}
	c := Compose(Col{NodeBase: NodeBase{PadTop: 2}, Children: []Node{area}}, 10, 8)
	for _, tc := range []struct{ x, y, want int }{
		{1, 2, 4},  // in view: "bb"
		{1, 1, 1},  // a row above: "aa", out of view
		{1, 0, 1},  // two above: still the first row
		{1, 4, 10}, // below: "dd", the row after the window
		{1, 9, 10}, // far below: still the last row
		{-3, 3, 6}, // left of the window: the row's start
		{20, 3, 8}, // right of it: the row's end
	} {
		got, r, ok := c.CaretIn("in", tc.x, tc.y)
		if !ok || got != tc.want || r.Y != 2 {
			t.Errorf("CaretIn(%d, %d) = %d %v %v, want %d", tc.x, tc.y, got, r, ok, tc.want)
		}
	}
	field := Input{NodeBase: NodeBase{ID: "f", W: Fixed(4)}, Value: "abcdefgh", Caret: 6, Focused: true}
	c = Compose(Col{Children: []Node{field}}, 10, 1)
	// The caret at 6 scrolls the field 3 columns: "defg" shows.
	if got, _, _ := c.CaretIn("f", 5, 0); got != 8 {
		t.Errorf("past the field's right edge: %d, want 8", got)
	}
	if got, _, _ := c.CaretIn("f", -1, 0); got != 2 {
		t.Errorf("past the field's left edge: %d, want 2", got)
	}
	if _, _, ok := c.CaretIn("nope", 0, 0); ok {
		t.Error("CaretIn found an Input that is not there")
	}
}

// A one-line field draws its selection, as a text area does.
func TestInputDrawsItsSelection(t *testing.T) {
	in := Input{NodeBase: NodeBase{W: Fixed(8)}, Value: "flatui/kit", SelStart: 7, SelEnd: 10, Caret: 10, Focused: true}
	out := in.Render(Rect{W: 8, H: 1})
	if !strings.Contains(out, "\x1b[7m") {
		t.Fatalf("no reverse-video selection in %q", out)
	}
	in.SelStart, in.SelEnd = 0, 0
	if out := in.Render(Rect{W: 8, H: 1}); strings.Contains(out, "\x1b[7m") {
		t.Fatalf("selection drawn with none: %q", out)
	}
}

// An Input scrolled out of view is still there for a drag that began on it.
func TestCaretInReachesAnInputOutOfView(t *testing.T) {
	c := Compose(Scroll{OffsetY: 3, Child: Col{Children: []Node{
		Input{NodeBase: NodeBase{ID: "in", H: Fixed(1)}, Value: "hello"},
		Text{String: "a\nb\nc\nd\ne\nf"},
	}}}, 10, 3)
	if at, r, ok := c.CaretIn("in", 2, 0); !ok || at != 2 || r != (Rect{Y: -3, W: 10, H: 1}) {
		t.Fatalf("CaretIn = %d %v %v", at, r, ok)
	}
}
