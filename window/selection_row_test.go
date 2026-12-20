package window

import (
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

func TestRowSelectionAppearance(t *testing.T) {
	for _, dark := range []bool{false, true} {
		d := ds.Default()
		p := d.Palette(dark)
		for _, hidden := range []bool{false, true} {
			d.HideSelectionEdge = hidden
			lk := fromDesign(&d, dark).look()
			for _, b := range []layout.Box{{Selected: true, Round: true}, {Fill: layout.FillSelection, Round: true}} {
				got := lk.selectionBox(b)
				if got.Background != p.RowTint || p.RowTint.A != 56 || got.Selected || (got.Edge == layout.SideLeft) == hidden {
					t.Errorf("dark %v hidden %v: %+v", dark, hidden, got)
				}
			}
			for _, b := range []layout.Box{{Fill: layout.FillSelectionRaised, Interactive: true}, {Fill: layout.FillSelectionInactive, Interactive: true}} {
				if got := lk.selectionBox(b); got.Edge != layout.SideNone || got.Background == nil {
					t.Errorf("inactive selection: %+v", got)
				}
			}
			for _, b := range []layout.Box{{Edge: layout.SideTop}, {Fill: layout.FillAccent}, {Fill: layout.FillSelectionInactive}, {Selected: true, Background: p.Content}} {
				if got := lk.selectionBox(b); got != b {
					t.Errorf("style changed unrelated box %+v", b)
				}
			}
		}
	}
}
