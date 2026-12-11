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
	// 28px, macOS menus 22pt with far fewer items. Regular's list rows,
	// controls and bars sit at IntelliJ New UI's and macOS's own (a 26pt
	// tree row, a 30pt button, a 38pt tab strip) with a 12pt label inset
	// in a control; Compact keeps IntelliJ's compact mode's (22, 24, 30,
	// a 6pt inset) and Comfortable steps up from Regular as far again.
	regularSizes     = Sizes{Row: 26, Control: 30, Bar: 38, Header: 44, Icon: 16, MenuRow: 30, MenuInset: 6, ControlInset: 12}
	compactSizes     = Sizes{Row: 22, Control: 24, Bar: 30, Header: 38, Icon: 14, MenuRow: 26, MenuInset: 5, ControlInset: 6}
	comfortableSizes = Sizes{Row: 30, Control: 34, Bar: 42, Header: 48, Icon: 16, MenuRow: 34, MenuInset: 8, ControlInset: 14}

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

// SelectionInactiveMix is how far the unfocused selection moves a surface
// toward the accent: selection is one role, the accent's tint, so a list
// without focus keeps its hue (a lighter step of the focused selection's)
// instead of turning a neutral gray that reads as another color.
const SelectionInactiveMix = 0.09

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
		p.SelectionActive = Mix(p.Content, a, 0.2)
		p.SelectionInactive = Mix(p.Content, a, SelectionInactiveMix)
		p.TextSelection = Mix(p.Content, a, 0.42)
		p.InfoTint = Mix(p.Content, a, 0.16)
		p.OnAccent = Hex("#0b1220")
	} else {
		p.AccentHover = shift(a, -0.06)
		p.SelectionActive = Mix(p.Content, a, 0.16)
		p.SelectionInactive = Mix(p.Content, a, SelectionInactiveMix)
		p.TextSelection = Mix(p.Content, a, 0.3)
		p.InfoTint = Mix(p.Content, a, 0.1)
		p.OnAccent = Hex("#ffffff")
	}
	if Contrast(p.OnAccent, a) < 4.5 { // a light accent in light mode, or a dark one in dark
		p.OnAccent = Hex("#ffffff")
		if Contrast(p.OnAccent, a) < Contrast(Hex("#0b1220"), a) {
			p.OnAccent = Hex("#0b1220")
		}
	}
	return p
}
