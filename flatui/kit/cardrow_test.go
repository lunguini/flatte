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
