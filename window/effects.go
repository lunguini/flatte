//go:build darwin || (js && wasm)

package window

// A theme's effects (theme.Palette.Glow and AccentEnd), shared by the
// AppKit and canvas painters. Both stay on small regions — a focus ring,
// a focused field, the caret, a primary button, an accent edge — so a
// frame costs about what it did, and neither touches text: a glow lights
// an edge, a gradient lies under a label.

// glowBlur is how far, in points, a glow spreads past the edge it lights.
// A focus ring's outer edge plus the glow stays inside damagePad.
const glowBlur = 3.0

// glows reports whether the theme lights the focus and the caret.
func (l look) glows() bool { return l.glow.A > 0 }

// fades reports whether accent fills fade to accentEnd.
func (l look) fades() bool { return l.accentEnd.A > 0 }

// endFor is the gradient's end for an accent fill whose start, the
// accent, became start (hovered, pressed, dimmed): the end moved as far.
func (l look) endFor(start rgba) rgba {
	e, a := l.accentEnd, l.accent
	c := func(v float64) float64 { return min(max(v, 0), 1) }
	return rgba{c(e.R + start.R - a.R), c(e.G + start.G - a.G), c(e.B + start.B - a.B), start.A}
}
