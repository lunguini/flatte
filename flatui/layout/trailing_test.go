package layout

import (
	"strings"
	"testing"
)

// fieldWithToggles is a 20-cell field with two trailing controls.
func fieldWithToggles(value string, caret int) Input {
	return Input{NodeBase: NodeBase{ID: "q", W: Fixed(20)}, Value: value, Caret: caret, Focused: true,
		Trailing: []Node{
			Label{NodeBase: NodeBase{ID: "case"}, Text: "Aa"},
			Label{NodeBase: NodeBase{ID: "word"}, Text: "W"},
		}}
}

// A terminal draws the controls at the field's end; the value stops a cell
// before them, scrolls to keep the caret there, and clicks on the
// controls are theirs.
func TestInputTrailingInATerminal(t *testing.T) {
	c := Compose(fieldWithToggles(strings.Repeat("x", 30), 30), 20, 1)
	line := plainLines(c.Frame)[0]
	if !strings.HasSuffix(line, " AaW") || strings.Count(line, "x") != 15 {
		t.Fatalf("field %q", line)
	}
	if x, _, ok := c.Cursor(); !ok || x != 15 {
		t.Fatalf("caret at %d, %v: want the last cell before the gap", x, ok)
	}
	for x, want := range map[int]string{0: "q", 15: "q", 17: "case", 18: "case", 19: "word"} {
		if got, _ := c.HitTest(x, 0); got != want {
			t.Errorf("HitTest(%d) = %q, want %q", x, got, want)
		}
	}
	if r := c.Rects["case"]; r != (Rect{X: 17, Y: 0, W: 2, H: 1}) {
		t.Fatalf("case at %+v", r)
	}
	// A Multiline field has no trailing controls.
	in := fieldWithToggles("x", 0)
	in.Multiline = true
	if _, ok := Compose(in, 20, 3).Rects["case"]; ok {
		t.Fatal("a text area drew trailing controls")
	}
}

// In a window the field's bezel spans the whole node, its text box stops
// short of the controls, and the controls sit inside the outline.
func TestInputTrailingInAWindow(t *testing.T) {
	in := fieldWithToggles("Ada", 0)
	in.W = Points(200)
	in.Trailing = []Node{Button{NodeBase: NodeBase{ID: "case", W: Points(24), H: Points(20)}, Label: "Aa", Plain: true}}
	s := LayoutScene(Col{Children: []Node{in}}, 300, 100, testMetrics)
	var op InputOp
	for _, o := range s.Ops {
		if i, ok := o.(InputOp); ok {
			op = i
		}
	}
	field, button := s.Rects["q"], s.Rects["case"]
	if op.Field != field {
		t.Fatalf("bezel %+v, field %+v", op.Field, field)
	}
	if button.X+button.W != field.X+field.W-trailingInset || button.X < field.X || button.Y < field.Y || button.Y+button.H > field.Y+field.H {
		t.Fatalf("control %+v outside field %+v", button, field)
	}
	if op.Rect.X+op.Rect.W > button.X-testMetrics.Step+0.001 {
		t.Fatalf("text box %+v runs under the control %+v", op.Rect, button)
	}
	if id, _ := s.HitTest(button.X+1, button.Y+1); id != "case" {
		t.Fatalf("a click on the control hits %q", id)
	}
	if id, _ := s.HitTest(field.X+5, field.Y+5); id != "q" {
		t.Fatalf("a click on the text hits %q", id)
	}
}

// An Input lays out and renders with and without Trailing controls: the
// text box is its content box less their room, never computed from itself.
func TestInputTextBoxWithAndWithoutTrailing(t *testing.T) {
	plain := Input{NodeBase: NodeBase{ID: "q", W: Fixed(20)}, Value: "abc", Caret: 3, Focused: true}
	if c := Compose(plain, 20, 1); !strings.HasPrefix(plainLines(c.Frame)[0], "abc") {
		t.Fatalf("plain field %q", plainLines(c.Frame)[0])
	}
	if got, want := plain.textBox(Rect{W: 20, H: 1}), (Rect{W: 20, H: 1}).insetBy(plain.insetSides()); got != want {
		t.Fatalf("plain text box %+v, want %+v", got, want)
	}
	with := fieldWithToggles("abc", 3)
	with.reserve = 4
	if got := with.textBox(Rect{W: 20, H: 1}); got.W != 16 {
		t.Fatalf("text box with trailing room: %+v", got)
	}
	if c := Compose(fieldWithToggles("abc", 3), 20, 1); !strings.HasSuffix(plainLines(c.Frame)[0], "AaW") {
		t.Fatalf("field with controls %q", plainLines(c.Frame)[0])
	}
	LayoutScene(plain, 200, 40, testMetrics)
	LayoutScene(fieldWithToggles("abc", 3), 200, 40, testMetrics)
}
