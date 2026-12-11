package window

import (
	"image/color"
	"testing"

	"github.com/lunguini/flatte"
	ds "github.com/lunguini/flatte/theme"
)

// TestGlassFloorIsTheLeastReadableTint: at every built-in palette's floor
// its text reads over black, white and grey desktops (Text and
// TextSecondary 4.5:1, TextMuted 3:1), one step less does not, and
// Flatte's own palettes stay well see-through (floor at most 0.8).
func TestGlassFloorIsTheLeastReadableTint(t *testing.T) {
	reads := func(p *ds.Palette, a float64) bool {
		for _, w := range glassWalls {
			c := p.Chrome
			c.A = uint8(a*0xff + 0.5)
			under := ds.Over(c, w)
			if ds.Contrast(p.Text, under) < 4.5 || ds.Contrast(p.TextSecondary, under) < 4.5 || ds.Contrast(p.TextMuted, under) < 3 {
				return false
			}
		}
		return true
	}
	for _, n := range ds.Builtin() {
		for name, p := range map[string]*ds.Palette{"light": &n.Theme.Light, "dark": &n.Theme.Dark} {
			floor := glassFloor(p.Chrome, p)
			if !reads(p, floor) {
				t.Errorf("%s %s: unreadable at its floor %.3f", n.Name, name, floor)
			}
			if floor > 0 && reads(p, floor-1.0/0xff) {
				t.Errorf("%s %s: floor %.3f is not the least", n.Name, name, floor)
			}
			if n.Name == "flatte" && floor > 0.8 {
				t.Errorf("flatte %s: floor %.3f leaves little to see through", name, floor)
			}
		}
	}
	if glassFloor(color.NRGBA{A: 0xff}, nil) != 1 {
		t.Error("no palette: not opaque")
	}
	// A palette whose text does not read on its own ground stays opaque.
	gray := color.NRGBA{0x80, 0x80, 0x80, 0xff}
	if f := glassFloor(gray, &ds.Palette{Text: gray, TextSecondary: gray, TextMuted: gray}); f != 1 {
		t.Errorf("unreadable palette: floor %.3f, want 1", f)
	}
}

func TestGlassOpacityAndWindowLevel(t *testing.T) {
	for _, tc := range []struct{ level, want float64 }{{0, 1}, {1, 0.75}, {0.5, 0.875}, {-1, 1}, {2, 0.75}} {
		if got := glassOpacity(tc.level, 0.75); got != tc.want {
			t.Errorf("glassOpacity(%v): %v, want %v", tc.level, got, tc.want)
		}
	}
	for _, tc := range []struct {
		frame  float64
		always bool
		want   float64
	}{{0, false, 0}, {0, true, flatte.DefaultTranslucency}, {0.25, true, 0.25}, {0.25, false, 0.25}} {
		if got := windowGlass(tc.frame, tc.always); got != tc.want {
			t.Errorf("windowGlass(%v, %v): %v, want %v", tc.frame, tc.always, got, tc.want)
		}
	}
}
