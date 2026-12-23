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
	// rowTint and rowTintInactive are a selected row's wash with and
	// without focus; zero leaves the row's own opaque fill.
	rowTint, rowTintInactive color.NRGBA
	hideSelectionEdge        bool
	// radius is a button's or field's corner radius; check a checkbox's
	// (both 0 for square).
	radius, check float64
	// focus is the focus ring, focusWidth its stroke, and control the
	// outline width of fields and secondary buttons.
	focus          rgba
	focusWidth     float64
	control        float64
	hover, pressed rgba // washes, over whatever is below
	// accent is the accent as an edge (a Box.Edge, a hovered toggle's
	// outline); fill is it behind a label or mark (a primary button, a
	// checked toggle, a slider's fill), fillHot fill under the pointer.
	accent, fill, fillHot rgba
	onAccent              rgba // text and marks on fill
	field, border         rgba // a field's or toggle's fill and outline
	knob                  rgba // an unchecked switch's thumb
	disabled              rgba // a disabled control's text and marks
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
	// grounds are the surfaces a slider sits on: Content and Chrome, and Chrome at its glass floor
	// over each of glassWalls, for a translucent window.
	grounds [5]rgba // 2 + len(glassWalls)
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
		accent: rgbaOf(p.Accent), fill: rgbaOf(p.Fill()), fillHot: rgbaOf(p.AccentHover), onAccent: rgbaOf(p.OnAccent),
		field: rgbaOf(p.Field), border: rgbaOf(p.ControlBorder),
		knob: rgbaOf(p.TextSecondary), disabled: rgbaOf(p.TextDisabled),
		filled: d.Controls == ds.ControlsFilled, tint: rgbaOf(p.Tint),
	}
	// The wash, unless the app set its own selection color, on the Theme
	// or in the palette.
	if same(t.Selection, p.SelectionActive) {
		if c := p.RowFill(true); c != p.SelectionActive {
			l.rowTint = c
		}
		if c := p.RowFill(false); c != p.SelectionInactive {
			l.rowTintInactive = c
		}
	}
	l.hideSelectionEdge = d.HideSelectionEdge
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
		l.accent, l.fill, l.focus, l.onAccent = a, a, a, onColor(a)
		l.fillHot = mix(a, l.onAccent, 0.12)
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
	l.grounds[0], l.grounds[1] = rgbaOf(p.Content), rgbaOf(p.Chrome)
	chrome := rgbaOf(p.Chrome)
	chrome.A = glassFloor(p.Chrome, p)
	for i, w := range glassWalls {
		l.grounds[2+i] = chrome.over(rgbaOf(w))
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

// selectionBox only changes paint. Explicit backgrounds, caller-supplied
// edges and the selection inside a text field keep their own treatment.
func (l *look) selectionBox(b layout.Box) layout.Box {
	if b.Background != nil {
		return b
	}
	var tint color.NRGBA
	switch {
	case b.Fill == layout.FillSelection || b.Selected && b.Fill == layout.FillNone:
		if tint = l.rowTint; tint.A == 0 {
			return b
		}
		if !l.hideSelectionEdge && b.Edge == layout.SideNone {
			b.Edge, b.EdgeFill = layout.SideLeft, layout.FillRowEdge
		}
	case b.Fill == layout.FillSelectionRaised || b.Interactive && b.Fill == layout.FillSelectionInactive:
		if tint = l.rowTintInactive; tint.A == 0 {
			return b
		}
	default:
		return b
	}
	b.Selected, b.Fill, b.Background = false, layout.FillNone, tint
	return b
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
	// Above 0.179 relative luminance black text contrasts more than white.
	if luminance(c) > 0.179 {
		return rgba{0.04, 0.07, 0.13, 1}
	}
	return rgba{1, 1, 1, 1}
}

// luminance is c's relative luminance (WCAG), alpha ignored.
func luminance(c rgba) float64 {
	lin := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// contrastRatio is the WCAG contrast ratio of two opaque colors, 1 to 21.
func contrastRatio(a, b rgba) float64 {
	x, y := luminance(a), luminance(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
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

// A slider's metrics in points: its track's height, the knob's diameter
// and a stop's dot.
const (
	sliderTrackH = 6.0
	sliderKnobD  = 16.0
	sliderDotD   = 3.0
)

// sliderTrackContrast is the least contrast a slider's unfilled track has
// against the ground under it: a visible track, not as heavy as the 3:1 a
// lone mark needs, since the knob and the filled part say where the value
// is.
const sliderTrackContrast = 2.0

// sliderTrackMaxA is the most opaque a slider track wash gets.
const sliderTrackMaxA = 0.9

// sliderTrackWash is a slider's unfilled track: the tint's color with the
// least opacity, from the switch track's, that reaches sliderTrackContrast
// on each of the grounds and on the card (the tint over it) they carry.
// A wash, so it also reads over a translucent window's blur.
func (l look) sliderTrackWash() rgba {
	w := l.switchTrack()
	reads := func(a float64) bool {
		w.A = a
		for _, g := range l.grounds {
			for _, under := range []rgba{g, l.tint.over(g)} {
				if contrastRatio(w.over(under), under) < sliderTrackContrast {
					return false
				}
			}
		}
		return true
	}
	lo, hi := w.A, sliderTrackMaxA
	if reads(lo) || !reads(hi) { // already reads; or cannot, so as strong as allowed
		w.A = lo
		if !reads(lo) {
			w.A = hi
		}
		return w
	}
	for range 12 { // opacity only helps: the least that reads, by bisection
		if mid := (lo + hi) / 2; reads(mid) {
			hi = mid
		} else {
			lo = mid
		}
	}
	w.A = hi
	return w
}

// sliderColors are a slider's parts: the unfilled track, the filled one,
// a stop's dot on each, the knob and its edge.
type sliderColors struct{ track, fill, dotOff, dotOn, knob, edge rgba }

// sliderColors are l's slider colors over a ground, title the theme's
// text color; fill, when set, is the filled part's color (else the accent,
// as the switch's on track).
func (l look) sliderColors(bg, title rgba, fill *rgba) sliderColors {
	c := sliderColors{track: l.sliderTrackWash(), fill: l.accent, knob: l.sliderKnob(title, bg)}
	if fill != nil {
		c.fill = *fill
	}
	c.dotOff, c.dotOn = title, onColor(c.fill)
	c.dotOff.A, c.dotOn.A = 0.32, 0.35 // quieter than the knob on both parts
	c.edge = title
	c.edge.A = 0.22 // a hairline for a light knob on a dark page
	if !l.dark {
		c.edge.A = 0.3 // and for a white knob on a light one, which has little else
	}
	if !l.filled {
		c.edge = l.border
	}
	return c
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

// sliderShape is where a slider's parts lie in its rect r: the knob's
// travel from x0 to x1 (the knob stays inside r), the knob's center kx
// for value (0..1), the middle line cy and the x of each of steps stops.
type sliderShape struct {
	x0, x1, kx, cy float64
	stops          []float64
}

func sliderShapeOf(r layout.PointRect, value float64, steps int) sliderShape {
	s := sliderShape{x0: r.X + sliderKnobD/2, x1: r.X + r.W - sliderKnobD/2, cy: r.Y + r.H/2}
	s.kx = s.x0 + min(max(value, 0), 1)*max(s.x1-s.x0, 0)
	s.stops = sliderStops(steps, s.x0, s.x1)
	return s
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
