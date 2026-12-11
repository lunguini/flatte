package window

import (
	"image/color"
	"math"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

// look is the design system's control recipe in a theme, shared by the
// AppKit and canvas painters: buttons, fields and toggles take the medium
// radius, hover and press are the palette's translucent washes, and focus
// is a ring in the Focus color at the focus stroke width. Filled controls
// (theme.ControlsFilled, the default) sit on the Tint wash with no
// outline; outlined ones on the Field color in the control border.
//
// Colors an app set on its window.Theme (Accent, Field, Border) win over
// the palette's, so a Theme built field by field keeps drawing in its own
// colors.
type look struct {
	// radius is a button's or field's corner radius; check a checkbox's
	// (both 0 for square).
	radius, check float64
	// focus is the focus ring, focusWidth its stroke, and control the
	// outline width of fields and secondary buttons.
	focus             rgba
	focusWidth        float64
	control           float64
	hover, pressed    rgba // washes, over whatever is below
	accent, accentHot rgba // a primary button and a checked toggle
	onAccent          rgba // text and marks on accent
	field, border     rgba // a field's or toggle's fill and outline
	knob              rgba // an unchecked switch's thumb
	disabled          rgba // a disabled control's text and marks
	// filled draws fields, secondary buttons and switch tracks on
	// tint (a wash over whatever is below) with no outline.
	filled bool
	tint   rgba
	// edge is a raised panel's hairline: the text color faint enough to
	// read as the panel's edge, not a border.
	edge rgba
	dark bool // the theme's appearance
	// lift is a filled control's surface, lighter than what it sits on
	// (white in light, where shadowed draws a soft shadow under it); inset
	// its pressed or on state, darker than what it covers.
	lift, inset rgba
	shadowed    bool
	// glow lights the focus ring, a focused field and the caret (zero:
	// none); accentEnd is where accent fills fade to (zero: solid). Both
	// are the palette's Glow and AccentEnd (effects.go).
	glow, accentEnd rgba
}

// raisedEdge is how much of the text color a raised panel's hairline
// takes over its surface, light and dark.
const (
	raisedEdgeLight = 0.10
	raisedEdgeDark  = 0.14
)

// look is t's control recipe.
func (t Theme) look() look {
	t = t.over(Dark())
	d := t.design
	if d == nil {
		d = &defaultDesign
	}
	p := t.palette()
	same := func(c color.Color, n color.NRGBA) bool { return rgbaOf(c) == rgbaOf(n) }
	l := look{
		focus: rgbaOf(p.Focus), focusWidth: positive(d.Stroke.Focus, 2), control: positive(d.Stroke.Control, 1),
		hover: rgbaOf(p.Hover), pressed: rgbaOf(p.Pressed),
		accent: rgbaOf(p.Accent), accentHot: rgbaOf(p.AccentHover), onAccent: rgbaOf(p.OnAccent),
		field: rgbaOf(p.Field), border: rgbaOf(p.ControlBorder),
		knob: rgbaOf(p.TextSecondary), disabled: rgbaOf(p.TextDisabled),
		filled: d.Controls == ds.ControlsFilled, tint: rgbaOf(p.Tint),
	}
	l.edge = rgbaOf(p.Text)
	l.edge.A = raisedEdgeLight
	if l.dark = t.appearance() == flatte.AppearanceDark; l.dark {
		l.edge.A = raisedEdgeDark
	}
	l.lift, l.inset = rgbaOf(p.Lift), rgbaOf(p.Inset)
	if l.lift.A == 0 { // a palette from before the tokens: the tint, and the pressed wash
		l.lift, l.inset = rgbaOf(p.Tint), rgbaOf(p.Pressed)
	}
	l.shadowed = l.filled && !l.dark && l.lift.A >= 1 // an opaque white control on a light page
	if l.tint.A == 0 {                                // a palette from before the token: the hover wash, a little deeper
		l.tint = rgbaOf(p.Hover)
		l.tint.A *= 1.2
	}
	l.glow, l.accentEnd = rgbaOf(p.Glow), rgbaOf(p.AccentEnd)
	if !same(t.Accent, p.Accent) { // the app's own accent: solid, and its own glow
		a := rgbaOf(t.Accent)
		l.accent, l.focus, l.onAccent = a, a, onColor(a)
		l.accentHot = mix(a, l.onAccent, 0.12)
		l.accentEnd = rgba{}
		if l.glow.A > 0 {
			l.glow = rgba{a.R, a.G, a.B, l.glow.A}
		}
	}
	if !same(t.Border, p.ControlBorder) { // the app's own outline: drawn, so outlined
		l.border, l.filled = rgbaOf(t.Border), false
	}
	if l.filled {
		l.knob = rgba{1, 1, 1, 1} // a white thumb on the tinted track, as macOS's
	}
	switch {
	case t.Radius < 0:
		// square
	case t.design != nil && t.Radius == smallRadius(t.design):
		l.radius, l.check = max(d.Radius.Md, 0), min(max(d.Radius.Sm, 0), checkRadius)
	default: // the app's own Radius: controls a point rounder, as before
		l.radius, l.check = t.Radius+1, min(t.Radius, checkRadius)
	}
	return l
}

// checkRadius is the roundest a 14-point checkbox gets before it reads as
// a radio button.
const checkRadius = 4.0

// smallRadius is the Theme.Radius fromDesign gives design: its small
// radius, or -1 (square) for none.
func smallRadius(design *ds.Theme) float64 {
	if design.Radius.Sm <= 0 {
		return -1
	}
	return design.Radius.Sm
}

func positive(v, fallback float64) float64 {
	if v > 0 {
		return v
	}
	return fallback
}

// onColor is the text color that reads on c: white on a dark fill, near
// black on a light one.
func onColor(c rgba) rgba {
	lin := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	// Above 0.179 relative luminance black text contrasts more than white.
	if 0.2126*lin(c.R)+0.7152*lin(c.G)+0.0722*lin(c.B) > 0.179 {
		return rgba{0.04, 0.07, 0.13, 1}
	}
	return rgba{1, 1, 1, 1}
}

// over is the wash w composited over c (both straight alpha, c opaque or
// not): what a hover or press wash looks like on a fill.
func (w rgba) over(c rgba) rgba {
	a := w.A + c.A*(1-w.A)
	if a == 0 {
		return rgba{}
	}
	ch := func(x, y float64) float64 { return (x*w.A + y*c.A*(1-w.A)) / a }
	return rgba{ch(w.R, c.R), ch(w.G, c.G), ch(w.B, c.B), a}
}

// wash is the hover wash at level hot blended toward the pressed wash at
// level down (0..1 each): a control's or row's pointer feedback.
func (l look) wash(hot, down float64) rgba {
	w := mix(l.hover, l.pressed, min(down, 1))
	w.A *= min(max(hot, down), 1)
	return w
}

// b2f is 1 for true.
func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// A focused filled field's halo: its stroke width in points and how much
// of the focus color it takes.
const (
	haloWidth = 3.0
	haloAlpha = 0.28
)

// fieldLook is a field's fill and its outline color and width (zero: no
// outline) at rest, under the pointer (hot) and focused, text being the
// theme's text color an outline brightens toward under the pointer.
func (l look) fieldLook(focused, hot bool, text rgba) (fill, outline rgba, width float64) {
	if l.filled {
		switch {
		case focused: // the field comes forward: its own color in the focus stroke
			return l.field, l.focus, l.control
		case hot:
			return l.hover.over(l.lift), rgba{}, 0
		}
		return l.lift, rgba{}, 0
	}
	outline, width = l.border, l.control
	if hot {
		outline = mix(outline, text, 0.22)
	}
	if focused { // the outline turns focus at the focus width
		outline, width = l.focus, l.focusWidth
	}
	return l.field, outline, width
}

// switchKnobInset is how far a filled switch's thumb stands in from its
// track, in points: a thumb nearly as tall as the track, as macOS's.
const switchKnobInset = 2.0

// switchTrack is a filled switch's track while off: the control tint
// twice over, so the white thumb reads on it.
func (l look) switchTrack() rgba {
	return l.tint.over(l.tint.over(l.tint))
}

// sliderKnob is a slider's knob: white (the switch's thumb) when controls
// are filled and the theme is light, a light grey on dark; the title
// color nearly, as before, when outlined.
func (l look) sliderKnob(title, bg rgba) rgba {
	if l.filled && !l.dark {
		return l.knob
	}
	return mix(title, bg, 0.05)
}

// disabledFade is how far a disabled control fades into its ground.
const disabledFade = 0.55

// dimmed is c faded for a disabled control over bg (see painter.dim).
func dimmed(c, bg rgba, disabled bool) rgba {
	switch {
	case !disabled:
		return c
	case c.A < 1:
		c.A *= 1 - disabledFade
		return c
	}
	return mix(c, bg, disabledFade)
}

// secondaryFillOf is a filled secondary button's fill: the tint, or for a
// destructive one (its label in ColorDanger) the danger tint, so it reads
// as destructive before its label is read.
func secondaryFillOf(l look, p *ds.Palette, st layout.TextStyle) rgba {
	if st.Color == layout.ColorDanger && st.Fg == nil {
		return rgbaOf(p.DangerTint)
	}
	return l.lift
}

// pressedOver is a control's fill while pressed: pressed in, the Inset
// wash over it — darker in both appearances, where a hover is lighter in
// dark — at the press level down (0..1), and the hover wash at hot.
func (l look) pressedOver(fill rgba, hot, down float64) rgba {
	if down > 0 {
		w := l.inset
		w.A *= min(down, 1)
		return w.over(fill)
	}
	return l.wash(hot, 0).over(fill)
}

// Lift shadow: a soft shadow under a lifted control on a light page, in
// points (offset down, blur) and its black's opacity.
const (
	liftShadowY     = 0.5
	liftShadowBlur  = 1.5
	liftShadowAlpha = 0.16
)

// fitSlack is how far, in points, a text may run past its rect before it
// is cut: floating-point sums along the layout leave a label measured to
// its text's width a few ulps short of it.
const fitSlack = 0.01

// overflows reports whether text w points wide runs past a rect rectW
// wide, so a truncating label cuts it.
func overflows(w, rectW float64) bool { return w > rectW+fitSlack }

// sliderStops are the x positions of a stepped slider's stops along its
// knob's travel from x0 to x1 (none for fewer than two steps).
func sliderStops(steps int, x0, x1 float64) []float64 {
	if steps < 2 {
		return nil
	}
	xs := make([]float64, steps)
	for i := range xs {
		xs[i] = x0 + float64(i)/float64(steps-1)*max(x1-x0, 0)
	}
	return xs
}
