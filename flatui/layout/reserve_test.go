package layout

import (
	"strings"
	"testing"
)

// Reserve makes an Auto label as wide as the widest of its texts, in both
// hosts, so labels in a column of rows line up; it shows its own text.
func TestLabelReserve(t *testing.T) {
	row := func(l Label) Node {
		return Row{Children: []Node{l, Label{NodeBase: NodeBase{ID: "after"}, Text: "x"}}}
	}
	l := Label{NodeBase: NodeBase{ID: "l"}, Text: "ab", Reserve: []Run{{Text: "abcdef"}, {Text: "abc"}}}
	c := Compose(row(l), 40, 1)
	if got := c.Rects["l"].W; got != 6 {
		t.Fatalf("terminal width %d, want 6", got)
	}
	if c.Rects["after"].X != 6 || !strings.HasPrefix(c.Frame, "ab    x") {
		t.Fatalf("terminal frame %q, after at %d", c.Frame, c.Rects["after"].X)
	}

	m := Metrics{Column: 8, Line: 16, Step: 8}
	m.MeasureText = func(text string, s TextStyle, _ float64) (float64, float64) {
		per := 7.0
		if s.Bold {
			per = 9
		}
		return float64(len(text)) * per, 16
	}
	if got := LayoutScene(row(l), 400, 20, m).Rects["l"].W; got != 42 {
		t.Fatalf("window width %v, want 42 (abcdef at 7)", got)
	}
	// A run's own style measures it; a zero one takes the label's.
	l.Reserve = []Run{{Text: "abcd", Style: TextStyle{Bold: true}}, {Text: "abcde"}}
	if got := LayoutScene(row(l), 400, 20, m).Rects["l"].W; got != 36 {
		t.Fatalf("window width %v, want 36 (bold abcd at 9)", got)
	}
	// Its own text wider than the reserve keeps its width.
	l.Text = "abcdefghij"
	if got := LayoutScene(row(l), 400, 20, m).Rects["l"].W; got != 70 {
		t.Fatalf("window width %v, want 70", got)
	}
}

// TextCode is code text: a terminal draws it as body text (its cells are
// the code font already).
func TestTextCodeInATerminal(t *testing.T) {
	if got, want := (TextStyle{Role: TextCode}).Render("x := 1"), (TextStyle{}).Render("x := 1"); got != want {
		t.Fatalf("code %q, body %q", got, want)
	}
}
