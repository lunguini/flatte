package layout

import (
	"testing"

	"github.com/lunguini/flatte/theme"
)

// A Wash is a second box of the same shape over the first in a scene, and
// composed over the fill in a terminal cell.
func TestWashGoesOverTheFill(t *testing.T) {
	b := Box{Fill: FillContent, Wash: FillInactive, Round: true, Flat: SideBottom}
	n := Col{NodeBase: NodeBase{ID: "t", W: Fixed(4), H: Fixed(1), NoPadding: true, Box: b}}
	var ops []BoxOp
	for _, op := range LayoutScene(n, 40, 20, Metrics{Column: 8, Line: 16, Step: 8, Border: 1}).Ops {
		if o, ok := op.(BoxOp); ok {
			ops = append(ops, o)
		}
	}
	if len(ops) != 2 || ops[0].Box.Fill != FillContent || ops[1].Box.Fill != FillInactive || ops[1].Box.Flat != SideBottom || !ops[1].Box.Round || ops[1].Rect != ops[0].Rect {
		t.Fatalf("ops %+v", ops)
	}

	p := theme.Default().Light
	prev := cellPalette.Swap(&p)
	defer cellPalette.Store(prev)
	got := cellBox(b).Background
	if want := theme.Over(p.Inactive, p.Content); got != want {
		t.Errorf("cell background %v, want %v", got, want)
	}
	if plain := cellBox(Box{Fill: FillContent}).Background; plain == got {
		t.Error("the wash changed nothing")
	}
}
