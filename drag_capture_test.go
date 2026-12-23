package flatte

import (
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

// In a cell host, a left-button drag that began on an Input keeps
// targeting it to the release, its carets reaching past its edges, as a
// window's does; other drags and plain hovering hit-test as usual.
func TestCellDragStaysOnTheInputItBeganOn(t *testing.T) {
	root := layout.Col{Children: []layout.Node{
		layout.Input{NodeBase: layout.NodeBase{ID: "field", W: layout.Fixed(4)}, Value: "abcdefgh", Focused: true},
		layout.Label{NodeBase: layout.NodeBase{ID: "below"}, Text: "below"},
	}}
	cell := &sessionCell{lastComp: layout.Compose(root, 10, 2)}
	route := func(m MouseEvent) MouseEvent {
		cell.target(&m)
		return m
	}
	press := route(MouseEvent{X: 1, Y: 0, Button: MouseLeft, Action: MousePress})
	if press.Target != "field" || !press.HasCaret || press.Caret != 1 {
		t.Fatalf("press = %+v", press)
	}
	drag := route(MouseEvent{X: 6, Y: 1, Button: MouseLeft, Action: MouseMotion})
	if drag.Target != "field" || !drag.HasCaret || drag.Caret != 6 || drag.TargetRect.W != 4 {
		t.Fatalf("drag past the field = %+v, want it on the field at 6", drag)
	}
	release := route(MouseEvent{X: 2, Y: 1, Button: MouseNone, Action: MouseRelease})
	if release.Target != "field" || !release.HasCaret {
		t.Fatalf("release outside = %+v, want it on the field", release)
	}
	if after := route(MouseEvent{X: 2, Y: 1, Button: MouseLeft, Action: MouseMotion}); after.Target != "below" {
		t.Fatalf("after the release a drag targets %q", after.Target)
	}

	route(MouseEvent{X: 1, Y: 0, Button: MouseLeft, Action: MousePress})
	if hover := route(MouseEvent{X: 2, Y: 1, Action: MouseMotion}); hover.Target != "below" {
		t.Fatalf("hover with no button down targets %q: the drag is over", hover.Target)
	}
	if drag := route(MouseEvent{X: 2, Y: 1, Button: MouseLeft, Action: MouseMotion}); drag.Target != "below" {
		t.Fatalf("a lost release left the drag on %q", drag.Target)
	}

	route(MouseEvent{X: 1, Y: 1, Button: MouseLeft, Action: MousePress}) // on the label
	if drag := route(MouseEvent{X: 1, Y: 0, Button: MouseLeft, Action: MouseMotion}); drag.Target != "field" {
		t.Fatalf("a drag from the label targets %q, want what is under it", drag.Target)
	}
	if drag := route(MouseEvent{X: 1, Y: 1, Button: MouseLeft, Action: MouseMotion}); drag.Target != "below" {
		t.Fatalf("a drag from the label was captured by %q", drag.Target)
	}
}
