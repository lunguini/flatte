package window

import (
	"image/color"
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

func TestThemeFillColor(t *testing.T) {
	for _, th := range []Theme{Dark(), Light()} {
		cases := map[layout.Fill]any{
			layout.FillSurface:   th.Surface,
			layout.FillField:     th.Field,
			layout.FillSeparator: th.palette().Divider, // the design's divider, not the control border
			layout.FillChrome:    th.palette().Chrome,
			layout.FillAccent:    th.palette().AccentFill,
		}
		for f, want := range cases {
			if got := th.fillColor(f); got != want {
				t.Errorf("fill %d = %v, want %v", f, got, want)
			}
		}
		if th.fillColor(layout.FillNone) != nil || th.fillColor(layout.Fill(99)) != nil {
			t.Error("FillNone and unknown roles must have no color")
		}
	}
}

// An app's own Surface and Field are the palette's raised surface and
// field: every fill that names them resolves to the one color, in the
// window theme and in the painter's.
func TestThemeOwnSurfaceAndFieldAreThePalettes(t *testing.T) {
	th := Dark()
	th.Surface = color.NRGBA{R: 0x20, G: 0x40, B: 0x60, A: 0xff}
	th.Field = color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	for _, f := range []layout.Fill{layout.FillSurface, layout.FillRaised} {
		if got := th.fillColor(f); got != th.Surface {
			t.Errorf("fill %d = %v, want the app's surface", f, got)
		}
	}
	if got := th.fillColor(layout.FillField); got != th.Field {
		t.Errorf("field = %v, want the app's", got)
	}
	if p := th.palette(); p.Raised != th.Surface || p.Field != th.Field {
		t.Errorf("palette raised %v field %v", p.Raised, p.Field)
	}
	if Dark().palette() != defaultDesign.Palette(true) {
		t.Error("a theme with the design's own colors copied the palette")
	}
}
