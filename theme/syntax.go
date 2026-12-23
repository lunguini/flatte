package theme

import (
	"image/color"
	"math"
)

// deriveSyntaxExtras fills roles that are useful to language-aware editors
// from the palette's existing text, status and syntax seeds. Schemes don't
// need to name every editor-specific token to get a complete palette.
func deriveSyntaxExtras(p *Palette) {
	y := &p.Syntax
	y.Namespace = deriveSyntaxRole(p, p.TextSecondary, []color.NRGBA{y.Variable, y.Type})
	y.Todo = deriveSyntaxRole(p, p.Warning, []color.NRGBA{y.Comment, y.DocComment})
	y.Label = deriveSyntaxRole(p, rotateHue(y.Type, -40), []color.NRGBA{y.Control, y.Type})
	y.FormatVerb = deriveSyntaxRole(p, rotateHue(y.Escape, 70), []color.NRGBA{y.String, y.Escape})
	y.StructTag = deriveSyntaxRole(p, rotateHue(y.Attribute, 55), []color.NRGBA{y.Attribute, y.Type})
	y.TypeParameter = deriveSyntaxRole(p, rotateHue(y.Type, 45), []color.NRGBA{y.Type, y.Label})
}

// deriveSyntaxRole keeps seed's color when it is readable and distinct,
// adjusting nearby lightness or hue only when it is too close to a peer.
// A 0.07 OKLab distance is visible at editor text sizes.
func deriveSyntaxRole(p *Palette, seed color.NRGBA, peers []color.NRGBA) color.NRGBA {
	const floor = 0.07
	bgs := [...]color.NRGBA{p.Content, p.CurrentLine, p.Diff.Add, p.Diff.Del}
	var candidate color.NRGBA
	for turn := 0; turn < 36; turn++ {
		rotated := rotateHue(seed, float64(turn)*10)
		for step := 0; step <= 12; step++ {
			for _, direction := range []float64{0, -1, 1} {
				candidate = shift(rotated, direction*float64(step)*0.02)
				for range 3 {
					for _, bg := range bgs {
						candidate = ensure(candidate, bg, 4.5)
					}
				}
				if distinctFrom(candidate, peers, floor) {
					return candidate
				}
			}
		}
	}
	return ensure(candidate, p.Content, 4.5)
}

func distinctFrom(c color.NRGBA, peers []color.NRGBA, floor float64) bool {
	for _, peer := range peers {
		a, b := toOKLab(c), toOKLab(peer)
		if math.Hypot(math.Hypot(a.L-b.L, a.a-b.a), a.b-b.b) < floor {
			return false
		}
	}
	return true
}

// rotateHue rotates an OKLab color around its lightness axis.
func rotateHue(c color.NRGBA, degrees float64) color.NRGBA {
	o := toOKLab(c)
	a := degrees * math.Pi / 180
	cos, sin := math.Cos(a), math.Sin(a)
	o.a, o.b = o.a*cos-o.b*sin, o.a*sin+o.b*cos
	return o.nrgba()
}
