package kit

import (
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

// A picked row of a Flush card fills the card a little inside its sides,
// its text a step in from the fill's edge; every row's text sits where a
// plain card's rows' text does.
func TestCardRowSelectionSpansTheCard(t *testing.T) {
	label := func(id, text string) layout.Node {
		return layout.Label{NodeBase: layout.NodeBase{ID: id}, Text: text}
	}
	flush := Section{ID: "s", Card: true, Flush: true, Children: []layout.Node{
		CardRow{ID: "a", Children: []layout.Node{label("ta", "first")}}.Layout(),
		CardRow{ID: "b", Selected: true, Children: []layout.Node{label("tb", "second")}}.Layout(),
	}}.Layout()
	plain := Section{ID: "p", Card: true, Children: []layout.Node{label("pa", "first"), label("pb", "second")}}.Layout()
	fs := layout.LayoutScene(flush, 300, 300, points)
	ps := layout.LayoutScene(plain, 300, 300, points)
	card := fs.Rects["s"]
	var fill layout.PointRect
	for _, op := range fs.Ops {
		if b, ok := op.(layout.BoxOp); ok && b.Box.Fill == layout.FillSelectionRaised {
			fill = b.Rect
		}
	}
	row := fs.Rects["b"]
	if fill.X != card.X+cardRowInset || fill.X+fill.W != card.X+card.W-cardRowInset || fill.Y != row.Y+cardRowInset {
		t.Fatalf("selection %+v in card %+v, row %+v", fill, card, row)
	}
	if text := fs.Rects["tb"]; text.X-fill.X < points.Step-cardRowInset || text.Y <= fill.Y {
		t.Fatalf("text %+v touches the fill %+v", text, fill)
	}
	if fs.Rects["ta"].X != ps.Rects["pa"].X || fs.Rects["ta"].Y-card.Y != ps.Rects["pa"].Y-ps.Rects["p"].Y {
		t.Fatalf("text moved: flush %+v, plain %+v", fs.Rects["ta"], ps.Rects["pa"])
	}
	if a := (CardRow{ID: "x", Selected: true, Active: true}.Layout().(layout.Col)); a.Box.Fill != layout.FillSelection {
		t.Fatalf("active selection fill %v", a.Box.Fill)
	}
}
