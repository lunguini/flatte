package theme

import (
	"image/color"
	"math"
)

// Pair is one value per appearance.
type Pair struct{ Light, Dark color.NRGBA }

// Density scales the shared sizes and the middle spacing steps.
type Density int

const (
	Regular Density = iota
	Compact
	Comfortable
)

// Roundness sets the corner radii.
type Roundness int

const (
	Subtle Roundness = iota
	Square
	Round
)

// Seeds are the few choices an app makes for an identity; zero values keep
// the theme's own (Regular, Subtle, its accent).
type Seeds struct {
	// Accent sets Accent and Focus per appearance, and derives
	// AccentFill, AccentHover, OnAccent, SelectionActive, SelectionInactive, TextSelection, Info
	// and Syntax.Func
	// from it.
	Accent    *Pair
	Density   Density
	Roundness Roundness
	// Controls draws fields, secondary buttons and switches filled (the
	// zero value) or outlined.
	Controls ControlStyle
	// Glow and AccentEnd set the window effects per appearance
	// (Palette.Glow and AccentEnd), after Accent: a zero color turns one
	// off.
	Glow, AccentEnd *Pair
}

var (
	regularSpace     = [6]float64{4, 8, 12, 16, 24, 32}
	compactSpace     = [6]float64{4, 6, 10, 12, 20, 28}
	comfortableSpace = [6]float64{4, 10, 14, 20, 28, 36}

	// Menu rows sit above list rows at every density, and Compact's still
	// clear a 13pt line by a comfortable margin: IntelliJ's popups are
	// 28px, macOS menus 22pt with far fewer items. List rows sit at
	// IntelliJ New UI's and macOS's own (a 26pt tree row); Compact keeps
	// IntelliJ's compact mode's 22 and Comfortable steps up as far again.
	// A control's label keeps a full side inset (ControlInset 8/12/14)
	// and its height gives the label the room above and below it to
	// match: that room, (Control − a 13pt line of about 15.6pt) / 2, is
	// about 0.75 of the side inset (6.2/9.2/10.2pt), so a control reads
	// a little wider than tall around its text, never twice. Bars and the
	// header keep their margin around a control (4/4/4 and 7/7/7pt).
	// Toggle glyphs keep one size at every density, as macOS's do: the
	// density moves the room around them, not the glyph. A card pads its
	// content two steps (CardInset 12/16/20) on every side; every inset
	// is on the 4pt grid.
	regularSizes     = Sizes{Row: 26, Control: 34, Bar: 42, Tab: 36, Header: 48, Icon: 16, MenuRow: 30, MenuInset: 6, ControlInset: 12, Check: 14, SwitchWidth: 28, SwitchHeight: 16, CardInset: 16, Line: 19}
	compactSizes     = Sizes{Row: 22, Control: 28, Bar: 36, Tab: 32, Header: 42, Icon: 14, MenuRow: 26, MenuInset: 4, ControlInset: 8, Check: 14, SwitchWidth: 28, SwitchHeight: 16, CardInset: 12, Line: 19}
	comfortableSizes = Sizes{Row: 30, Control: 36, Bar: 44, Tab: 40, Header: 50, Icon: 16, MenuRow: 34, MenuInset: 8, ControlInset: 14, Check: 14, SwitchWidth: 28, SwitchHeight: 16, CardInset: 20, Line: 19}

	subtleRadii = Radii{Sm: 6, Md: 8, Lg: 12}
	squareRadii = Radii{}
	roundRadii  = Radii{Sm: 10, Md: 12, Lg: 18}
)

// Fit is s for interface text whose line is line points tall: Line is
// that line, and the heights that hold text (Row, MenuRow, Control, Bar,
// Tab, Header) are never less than it and the smallest margin the design
// leaves around one, Compact's around the default text. A bar and a header
// still clear a control by as much as they do there. At the default text
// no density's height moves. A window fits its sizes to its own font, so
// layout.Metrics.Sizes, and every node sized by a token, already are.
func (s Sizes) Fit(line float64) Sizes {
	if !(line > 0) || math.IsInf(line, 0) {
		return s
	}
	s.Line = line
	hold := func(v *float64, regular, margin float64) {
		if !(*v > 0) { // not set: the regular size, as layout reads it
			*v = regular
		}
		*v = max(*v, line+margin)
	}
	hold(&s.Row, regularSizes.Row, 2)
	hold(&s.MenuRow, regularSizes.MenuRow, 6)
	hold(&s.Control, regularSizes.Control, 8) // a control's 4pt inset, above and below
	hold(&s.Tab, regularSizes.Tab, 12)
	hold(&s.Bar, regularSizes.Bar, 16)
	hold(&s.Header, regularSizes.Header, 22)
	return s
}

// With is t with the seeds applied.
func (t Theme) With(s Seeds) Theme {
	switch s.Density {
	case Compact:
		t.Space, t.Size = compactSpace, compactSizes
	case Comfortable:
		t.Space, t.Size = comfortableSpace, comfortableSizes
	}
	switch s.Roundness {
	case Square:
		t.Radius = squareRadii
	case Round:
		t.Radius = roundRadii
	}
	if s.Controls != ControlsFilled {
		t.Controls = s.Controls
	}
	if s.Accent != nil {
		t.Light = withAccent(t.Light, s.Accent.Light, false)
		t.Dark = withAccent(t.Dark, s.Accent.Dark, true)
	}
	if s.Glow != nil {
		t.Light.Glow, t.Dark.Glow = s.Glow.Light, s.Glow.Dark
	}
	if s.AccentEnd != nil {
		t.Light.AccentEnd, t.Dark.AccentEnd = s.AccentEnd.Light, s.AccentEnd.Dark
	}
	return t
}

// codeContrast is what code's colors reach on the content surface and
// the caret's line in the default theme and seeded accents: 7:1, the
// WCAG enhanced level (IntelliJ's New UI keywords sit near 10:1, its
// strings near 6:1).
const codeContrast = 7.0

// SelectionContrast is what the focused selection (SelectionActive)
// reaches against every surface a selected row sits on — the content,
// the chrome, a raised popover and a tinted card — and
// SelectionInactiveContrast the unfocused one's (SelectionInactive): a
// selection that is seen at a glance, and a quieter one that still
// stands off the surface. Both are the accent's tint (one hue), mixed
// from the content toward the accent no further than keeps Text at 4.5:1
// on it.
//
// They hold for those opaque colors: a terminal's rows, and a window's
// when the app set its own. The translucent wash a window draws otherwise
// (Palette.RowFill) is not held to them. In the default theme it stands
// off the content by 1.36:1 focused and 1.16:1 unfocused in light, 1.62:1
// and 1.25:1 in dark. The focused row's mark is RowEdge, at 3:1 or more
// (Check); an unfocused row, or any with Theme.HideSelectionEdge, has the
// wash alone.
const (
	SelectionContrast         = 1.6
	SelectionInactiveContrast = 1.3
)

// selectionChroma and selectionInactiveChroma are the least share of the
// accent's chroma the focused and the unfocused selection keep, however
// light their mix: the focused one a clear blue, not the content's grey
// with a little blue in it; the unfocused one nearly as much (about 90%
// of the focused one's in a dark palette, 70% in a light one, where the
// sRGB gamut caps a pale blue's): still the accent, calmer by lightness
// alone, not greyed out.
const (
	selectionChroma         = 0.55
	selectionInactiveChroma = 0.5
)

// selectionTint is the accent's tint over p's content that stands off
// each surface a selected row sits on by need: the least mix toward a
// that does, else the mix that stands off them most while text can still
// read on it (black or white at 7:1). Text that falls short on it — a
// low-contrast scheme's — is conformed to it afterwards, as on any fill.
func selectionTint(p *Palette, a color.NRGBA, need, chroma float64) color.NRGBA {
	surfaces := []color.NRGBA{p.Content, p.Chrome, p.Raised, Over(p.Tint, p.Content)}
	reads := func(c color.NRGBA) bool {
		return max(Contrast(Hex("#000000"), c), Contrast(Hex("#ffffff"), c)) >= 7
	}
	ac := toOKLab(a)
	// The mix's lightness in the accent's own hue, at least chroma of
	// its chroma.
	tint := func(m float64) color.NRGBA {
		c := toOKLab(Mix(p.Content, a, m))
		k := max(m, chroma)
		c.a, c.b = ac.a*k, ac.b*k
		return c.nrgba()
	}
	best, bestOff := p.Content, 0.0
	for i := 4; i <= 100; i++ {
		c := tint(float64(i) / 100)
		if !reads(c) {
			break
		}
		off := worst(c, surfaces...)
		if off >= need {
			return c
		}
		if off > bestOff {
			best, bestOff = c, off
		}
	}
	return best
}

// withAccent derives p's accent family from a: hover a step toward
// contrast, selection a tint of it over the content surface.
func withAccent(p Palette, a color.NRGBA, dark bool) Palette {
	p.Accent, p.Focus, p.Info = a, a, a
	p.RowTint, p.RowEdge = a, a
	p.RowTint.A = rowAlpha
	// A theme's glow takes the new accent; its fade was drawn for the old
	// one, so the accent's fills turn solid.
	if p.Glow.A != 0 {
		p.Glow = color.NRGBA{a.R, a.G, a.B, p.Glow.A}
	}
	p.AccentEnd = color.NRGBA{}
	// Functions are code: the accent's hue, at code's 7:1 on the content
	// and the caret's line (a step darker in light, lighter in dark).
	p.Syntax.Func = a
	for range 3 {
		p.Syntax.Func = ensure(ensure(p.Syntax.Func, p.Content, codeContrast), p.CurrentLine, codeContrast)
	}
	if dark {
		p.TextSelection = Mix(p.Content, a, 0.42)
		p.InfoTint = Mix(p.Content, a, 0.16)
	} else {
		p.TextSelection = Mix(p.Content, a, 0.3)
		p.InfoTint = Mix(p.Content, a, 0.1)
	}
	p.SelectionActive = selectionTint(&p, a, SelectionContrast, selectionChroma)
	p.SelectionInactive = selectionTint(&p, a, SelectionInactiveContrast, selectionInactiveChroma)
	p.rowsDerived()
	fillAccent(&p, dark)
	return p
}

// Labels on the accent's fill: white, or near-black when white would
// need the fill to go muddy.
var (
	onFillLight = Hex("#ffffff")
	onFillDark  = Hex("#0b1220")
)

const (
	// accentHoverStep is how far a fill's hover moves in lightness:
	// darker in light, lighter in dark.
	accentHoverStep = 0.06
	// fillMaxDrop is the most a fill darkens below the accent for a
	// white label (OKLab L).
	fillMaxDrop = 0.30
	// fillMinChroma is the least OKLab chroma an accent needs to deepen:
	// a greyer one (graphite, a muted sage) only turns muddy darker, and
	// keeps a dark label. A deepened fill keeps at least this much, so it
	// stands off a neutral track by its hue (Check).
	fillMinChroma = 0.08
	// fillWarmFrom and fillWarmTo bound the warm hues (OKLCH degrees,
	// orange to yellow) that turn brown or olive darker, and keep a dark
	// label.
	fillWarmFrom, fillWarmTo = 40.0, 125.0
	// fillChroma is how much more saturated the deeper fill gets, so it
	// reads as the accent, vivid, not as a dimmed one.
	fillChroma = 1.15
)

// fillAccent derives p's accent fill from p.Accent: the fill, its hover
// and the label on both. The fill is the accent when white reads on it
// (and on its hover and washes); else the accent's hue a step deeper and
// more saturated, as little as white needs, within fillMaxDrop, for an
// accent that is neither grey nor warm; else the accent with whichever
// label reads better (a near-black one on a light accent), stepped away
// from the label as far as its hover and pressed washes need. A theme's fade (AccentEnd) is
// moved to read under the label too.
func fillAccent(p *Palette, dark bool) {
	a := p.Accent
	step := -accentHoverStep
	if dark {
		step = accentHoverStep
	}
	reads := func(fg, fill color.NRGBA) float64 {
		return worst(fg, fill, shift(fill, step), Over(p.Hover, fill), Over(p.Pressed, fill), Over(p.Inset, fill))
	}
	o := toOKLab(a)
	chroma := math.Hypot(o.a, o.b)
	hue := math.Atan2(o.b, o.a) * 180 / math.Pi
	if hue < 0 {
		hue += 360
	}
	drop := fillMaxDrop
	if chroma < fillMinChroma || hue >= fillWarmFrom && hue <= fillWarmTo {
		drop = 0 // white only if it already reads on the accent
	}
	chroma *= fillChroma
	for d := 0.0; d <= drop+1e-9; d += 0.01 {
		fill := a
		if d > 0 {
			fill = vivid(o, o.L-d, chroma)
		}
		if reads(onFillLight, fill) >= 4.5 {
			p.AccentFill, p.AccentHover, p.OnAccent = fill, shift(fill, step), onFillLight
			if p.AccentEnd.A != 0 {
				p.AccentEnd = ensure(p.AccentEnd, p.OnAccent, 4.5) // and along the fade
			}
			return
		}
	}
	p.AccentFill, p.OnAccent = a, onFillLight
	away := -0.01 // from the label: darker under white, lighter under near-black
	if reads(onFillDark, a) > reads(onFillLight, a) {
		p.OnAccent, away = onFillDark, 0.01
	}
	for d := 0.0; d <= fillMaxDrop+1e-9 && reads(p.OnAccent, p.AccentFill) < 4.5; d += 0.01 {
		p.AccentFill = shift(a, d*away/0.01) // a step so its pressed inset reads too
	}
	p.AccentHover = ensure(shift(p.AccentFill, step), p.OnAccent, 4.5) // the label reads on the hover too
	if p.AccentEnd.A != 0 {
		p.AccentEnd = ensure(p.AccentEnd, p.OnAccent, 4.5)
	}
}

// vivid is o's hue at lightness l and chroma c, or as near c as sRGB
// holds there.
func vivid(o oklab, l, c float64) color.NRGBA {
	h := math.Atan2(o.b, o.a)
	lo, hi := 0.0, c
	for range 20 {
		mid := (lo + hi) / 2
		if (oklab{l, mid * math.Cos(h), mid * math.Sin(h)}).inGamut() {
			lo = mid
		} else {
			hi = mid
		}
	}
	if (oklab{l, c * math.Cos(h), c * math.Sin(h)}).inGamut() {
		lo = c
	}
	return oklab{l, lo * math.Cos(h), lo * math.Sin(h)}.nrgba()
}
