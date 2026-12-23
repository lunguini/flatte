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

// A window draws the selection color an app sets in its palette, not the
// theme's wash over it.
func TestRowSelectionUsesTheAppsColor(t *testing.T) {
	own := ds.Hex("#ffcc00")
	active, inactive := layout.Box{Selected: true, Interactive: true, Round: true}, layout.Box{Fill: layout.FillSelectionInactive, Interactive: true}
	for _, dark := range []bool{false, true} {
		d := ds.Default()
		d.Palette(dark).SelectionActive = own
		th := fromDesign(&d, dark)
		lk := th.look()
		for _, b := range []layout.Box{active, inactive, {Fill: layout.FillSelection}, {Fill: layout.FillSelectionRaised}} {
			if got := lk.selectionBox(b); got != b {
				t.Errorf("dark %v: own SelectionActive repainted %+v as %+v", dark, b, got)
			}
		}
		if c, _ := layout.FillColor(th.palette(), layout.FillSelection); rgbaOf(th.Selection) != rgbaOf(own) || c != own {
			t.Errorf("dark %v: draws %v and %v, want %v", dark, th.Selection, c, own)
		}

		d = ds.Default()
		d.Palette(dark).SelectionInactive = own
		lk = fromDesign(&d, dark).look()
		if got := lk.selectionBox(inactive); got != inactive {
			t.Errorf("dark %v: own SelectionInactive repainted as %+v", dark, got)
		}
		if got := lk.selectionBox(active); got.Background != d.Palette(dark).RowTint {
			t.Errorf("dark %v: the focused row lost its wash: %+v", dark, got)
		}
	}
}
