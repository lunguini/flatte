package window

import (
	"image/color"
	"math"

	"github.com/lunguini/flatte"
	ds "github.com/lunguini/flatte/theme"
)

// glassWalls are the desktops a translucent window's text must read over,
// at worst: black, white and a busy mid grey. The blur is assumed to pass
// them through unchanged (the system material's own tint, which helps, is
// not counted on: it differs by macOS version and is not measurable here).
var glassWalls = []color.NRGBA{{0, 0, 0, 0xff}, {0xff, 0xff, 0xff, 0xff}, {0x80, 0x80, 0x80, 0xff}}

// glassFloor is the least opacity, 0 to 1, at which a translucent window
// lays its background bg over the blur so p's text still reads over any
// of glassWalls: Text and TextSecondary at 4.5:1 and TextMuted (captions,
// gutters, icons) at 3:1, WCAG 2's floors for text and non-text marks.
// Measured, it is about 0.72 (light) and 0.75 (dark) for Flatte's own
// palettes, 0.7 for Neon and up to 0.98 for the hand-made schemes
// (Solarized, Gruvbox), whose secondary text sits close to their ground.
func glassFloor(bg color.NRGBA, p *ds.Palette) float64 {
	if p == nil {
		return 1
	}
	reads := func(a uint8) bool {
		for _, w := range glassWalls {
			under := ds.Over(color.NRGBA{bg.R, bg.G, bg.B, a}, w)
			if ds.Contrast(p.Text, under) < 4.5 || ds.Contrast(p.TextSecondary, under) < 4.5 || ds.Contrast(p.TextMuted, under) < 3 {
				return false
			}
		}
		return true
	}
	// Opacity only helps (the ground tends to bg, which the palette is
	// made for), so the least that reads is found by bisection.
	lo, hi := 0, 0xff
	if reads(0) {
		return 0
	}
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if reads(uint8(mid)) {
			hi = mid
		} else {
			lo = mid
		}
	}
	return float64(hi) / 0xff
}

// glassOpacity is how opaque a window at translucency level (0 to 1) lays
// its background over the blur, given its theme's floor: opaque at 0, the
// floor at 1, in a straight line between.
func glassOpacity(level, floor float64) float64 {
	level = math.Max(0, math.Min(1, level))
	return 1 - level*(1-floor)
}

// windowGlass is a window's translucency level: its frame's, else
// DefaultTranslucency for a window whose Options.Translucent keeps it
// translucent always.
func windowGlass(frame float64, always bool) float64 {
	if frame == 0 && always {
		return flatte.DefaultTranslucency
	}
	return frame
}
