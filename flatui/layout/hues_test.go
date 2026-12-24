package layout

import (
	"testing"

	"github.com/lunguini/flatte/theme"
)

// A kind's hue is seen on every surface a file's icon lies on, in every
// theme Flatte ships.
func TestHuesAreSeenInEveryTheme(t *testing.T) {
	for _, named := range theme.Builtin() {
		for _, dark := range []bool{false, true} {
			th := named.Theme
			p := th.Palette(dark)
			for c := ColorBlue; c <= ColorSlate; c++ {
				hue := hueOf(p, c)
				if TextColorOf(p, TextStyle{Color: c}) != hue {
					t.Fatalf("hue %d does not resolve to its color", c)
				}
				for name, on := range map[string]float64{
					"chrome": theme.Contrast(hue, p.Chrome), "content": theme.Contrast(hue, p.Content), "raised": theme.Contrast(hue, p.Raised),
					"selection": theme.Contrast(hue, theme.Over(p.RowFill(true), p.Chrome)), "quiet selection": theme.Contrast(hue, theme.Over(p.RowFill(false), p.Chrome)),
				} {
					if on < hueContrast {
						t.Errorf("%s dark %v: hue %d on %s has contrast %.2f", named.Name, dark, c, name, on)
					}
				}
			}
		}
	}
}
