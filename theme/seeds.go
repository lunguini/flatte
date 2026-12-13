package theme

import "image/color"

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
	// AccentHover, SelectionActive, SelectionInactive, TextSelection, Info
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
	regularSizes     = Sizes{Row: 26, Control: 34, Bar: 42, Header: 48, Icon: 16, MenuRow: 30, MenuInset: 6, ControlInset: 12, Check: 14, SwitchWidth: 28, SwitchHeight: 16, CardInset: 16}
	compactSizes     = Sizes{Row: 22, Control: 28, Bar: 36, Header: 42, Icon: 14, MenuRow: 26, MenuInset: 4, ControlInset: 8, Check: 14, SwitchWidth: 28, SwitchHeight: 16, CardInset: 12}
	comfortableSizes = Sizes{Row: 30, Control: 36, Bar: 44, Header: 50, Icon: 16, MenuRow: 34, MenuInset: 8, ControlInset: 14, Check: 14, SwitchWidth: 28, SwitchHeight: 16, CardInset: 20}

	subtleRadii = Radii{Sm: 6, Md: 8, Lg: 12}
	squareRadii = Radii{}
	roundRadii  = Radii{Sm: 10, Md: 12, Lg: 18}
)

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
		p.AccentHover = shift(a, 0.06)
		p.TextSelection = Mix(p.Content, a, 0.42)
		p.InfoTint = Mix(p.Content, a, 0.16)
		p.OnAccent = Hex("#0b1220")
	} else {
		p.AccentHover = shift(a, -0.06)
		p.TextSelection = Mix(p.Content, a, 0.3)
		p.InfoTint = Mix(p.Content, a, 0.1)
		p.OnAccent = Hex("#ffffff")
	}
	p.SelectionActive = selectionTint(&p, a, SelectionContrast, selectionChroma)
	p.SelectionInactive = selectionTint(&p, a, SelectionInactiveContrast, selectionInactiveChroma)
	if Contrast(p.OnAccent, a) < 4.5 { // a light accent in light mode, or a dark one in dark
		p.OnAccent = Hex("#ffffff")
		if Contrast(p.OnAccent, a) < Contrast(Hex("#0b1220"), a) {
			p.OnAccent = Hex("#0b1220")
		}
	}
	return p
}
