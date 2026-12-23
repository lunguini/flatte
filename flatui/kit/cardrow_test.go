package kit

import (
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/theme"
)

// A picked row of a Flush card fills the card the menu inset inside its
// sides and its hairlines, and its text stands at least as far inside the
// fill as the fill inside the card: the two insets are one relationship
// (MenuInset and a step), not two magic numbers.
func TestCardRowSelectionSpansTheCard(t *testing.T) {
	label := func(id, text string) layout.Node {
		return layout.Label{NodeBase: layout.NodeBase{ID: id}, Text: text}
	}
	flush := Section{ID: "s", Card: true, Flush: true, Children: []layout.Node{
		CardRow{ID: "a", Children: []layout.Node{label("ta", "first")}}.Layout(),
		CardRow{ID: "b", Selected: true, Children: []layout.Node{label("tb", "second")}}.Layout(),
	}}.Layout()
	fs := layout.LayoutScene(flush, 300, 300, points)
	card := fs.Rects["s"]
	inset := theme.Default().Size.MenuInset
	var fill layout.PointRect
	for _, op := range fs.Ops {
		if b, ok := op.(layout.BoxOp); ok && b.Box.Fill == layout.FillSelectionRaised {
			fill = b.Rect
		}
	}
	if fill != fs.Rects["b"] {
		t.Fatalf("selection %+v is not the row's node %+v", fill, fs.Rects["b"])
	}
	if fill.X != card.X+inset || fill.X+fill.W != card.X+card.W-inset || fill.Y < fs.Rects["a"].Y+fs.Rects["a"].H+inset {
		t.Fatalf("selection %+v in card %+v after row %+v: want %v in", fill, card, fs.Rects["a"], inset)
	}
	if text := fs.Rects["tb"]; text.X-fill.X < fill.X-card.X || text.Y-fill.Y < fill.X-card.X {
		t.Fatalf("text %+v is nearer the fill's edge %+v than the fill the card's", text, fill)
	}
	row := CardRow{ID: "x", Selected: true, Active: true}.Layout()
	as := layout.LayoutScene(row, 300, 100, points)
	for _, op := range as.Ops {
		if b, ok := op.(layout.BoxOp); ok && b.ID == "x" && b.Box.Fill != layout.FillSelection {
			t.Fatalf("active selection fill %v", b.Box.Fill)
		}
	}
}

// A Flush card's row fills stand the same inset in from the card on all
// four sides (the first row's top, the last row's bottom, both sides), and
// a row's content sits in its fill as a control's label does in its
// bezel: the control inset across, from either side (so trailing content
// ends as far in as the text starts), and a step above and below, about
// 1.3 times as wide as tall around the text, at every density.
func TestCardRowInsetsAreEven(t *testing.T) {
	for _, d := range []theme.Density{theme.Compact, theme.Regular, theme.Comfortable} {
		th := theme.Default().With(theme.Seeds{Density: d})
		m := points
		m.Sizes, m.Step = th.Size, th.Space[1]
		row := func(id string) layout.Node {
			return CardRow{ID: id, Selected: true, Children: []layout.Node{
				layout.Row{NodeBase: layout.NodeBase{ID: id + ":content", W: layout.Grow(1)}, Children: []layout.Node{layout.Label{Text: "title"}}},
			}}.Layout()
		}
		s := layout.LayoutScene(Section{ID: "s", Card: true, Flush: true, Children: []layout.Node{row("a"), row("b")}}.Layout(), 300, 300, m)
		var card layout.PointRect // the card's surface, not its section
		for _, op := range s.Ops {
			if b, ok := op.(layout.BoxOp); ok && b.Box.Fill == layout.FillTint {
				card = b.Rect
			}
		}
		first, last := s.Rects["a"], s.Rects["b"]
		inset := th.Size.MenuInset
		for name, got := range map[string]float64{
			"left": first.X - card.X, "right": card.X + card.W - (first.X + first.W),
			"top": first.Y - card.Y, "bottom": card.Y + card.H - (last.Y + last.H),
		} {
			if got != inset {
				t.Errorf("density %v: fill %s inset %v, want %v", d, name, got, inset)
			}
		}
		content := s.Rects["a:content"]
		left, right := content.X-first.X, first.X+first.W-(content.X+content.W)
		top, bottom := content.Y-first.Y, first.Y+first.H-(content.Y+content.H)
		// The text lands on a plain card's: the card inset from the card.
		if want := th.Size.CardInset - th.Size.MenuInset; left != want || right != left {
			t.Errorf("density %v: content inset left %v right %v, want %v", d, left, right, want)
		}
		if top != m.Step || bottom != top {
			t.Errorf("density %v: content inset top %v bottom %v, want %v", d, top, bottom, m.Step)
		}
		if r := left / top; r < 1.2 || r > 1.6 {
			t.Errorf("density %v: side/vertical %.2f, want about 1.3", d, r)
		}
	}
}
