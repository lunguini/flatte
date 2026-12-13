package window

import (
	"image/color"
	"testing"

	ds "github.com/lunguini/flatte/theme"
)

// In a translucent window the selection stands off the glass ground as it
// does off an opaque one, over a desktop of the window's own appearance
// (a light window over a white wall, a dark one over black) at the
// fullest translucency, in every built-in theme: the focused one by
// theme.SelectionContrast, the unfocused by SelectionInactiveContrast.
// (An opaque fill cannot stand off every wall: over a mid-grey one, or a
// wall of the other appearance, the glass ground can match its
// lightness.)
func TestSelectionReadsOnGlass(t *testing.T) {
	for _, n := range ds.Builtin() {
		for _, dark := range []bool{false, true} {
			p := n.Theme.Palette(dark)
			wall := color.NRGBA{0xff, 0xff, 0xff, 0xff}
			if dark {
				wall = color.NRGBA{0, 0, 0, 0xff}
			}
			a := glassOpacity(1, glassFloor(p.Chrome, p))
			ground := ds.Over(color.NRGBA{p.Chrome.R, p.Chrome.G, p.Chrome.B, uint8(a*0xff + 0.5)}, wall)
			for _, s := range []struct {
				name string
				fill color.NRGBA
				need float64
			}{{"SelectionActive", p.SelectionActive, ds.SelectionContrast}, {"SelectionInactive", p.SelectionInactive, ds.SelectionInactiveContrast}} {
				if r := ds.Contrast(s.fill, ground); r < s.need {
					t.Errorf("%s dark=%v: %s on glass is %.2f:1, want %.2f", n.Name, dark, s.name, r, s.need)
				}
			}
		}
	}
}
