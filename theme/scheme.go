package theme

import (
	"image/color"
	"strings"
)

// Scheme is a color scheme as its author names it, for both appearances:
// the surfaces, the text shades, an accent, the statuses and the colors
// its syntax is drawn in. Theme makes a Theme of it: Flatte's type scale,
// spacing, sizes and radii; the accent family, status tints, selection,
// hover washes, diff fills, the rest of the syntax palette and the ANSI
// palette derived from its colors; and a text color that falls short of
// the contrast checks (Check) shifted in lightness, as little as needed,
// until it passes. Builtin has Flatte's own and a few well-known ones.
type Scheme struct {
	Light, Dark SchemeColors
}

// SchemeColors is what a scheme's author chooses for one appearance. A
// zero syntax color takes the role's default (Type from the accent,
// Comment from TextMuted, Variable from Text, and so on); Namespace, Todo,
// Label, FormatVerb, StructTag and TypeParameter derive from those existing
// text, status and syntax colors. A zero Info is the accent.
type SchemeColors struct {
	Canvas, Chrome, Content, Field, Raised color.NRGBA
	Text, TextSecondary, TextMuted         color.NRGBA
	Accent                                 color.NRGBA
	Info, Success, Warning, Danger         color.NRGBA

	Keyword, Type, Function, String, Number, Constant color.NRGBA
	Comment, Operator, Tag, Attribute                 color.NRGBA
}

// Theme is the scheme as a Theme: the default's type, space, sizes, radii
// and strokes over the two derived palettes.
func (s Scheme) Theme() Theme {
	t := Default()
	light, dark := s.Light, s.Dark
	if light == (SchemeColors{}) { // a scheme of one appearance is itself in both
		light = dark
	}
	if dark == (SchemeColors{}) {
		dark = light
	}
	t.Light, t.Dark = light.palette(false), dark.palette(true)
	return t
}

// palette is c's appearance: everything derived, then conformed to Check.
// The colors conform shifted are fed back and derived again, so the
// tints, fills and selections drawn from them are drawn from the shifted
// ones, then conformed once more (a derived fill can move a text color's
// floor).
func (c SchemeColors) palette(dark bool) Palette {
	p := c.derive(dark)
	conform(&p, dark)
	c.Text, c.TextSecondary, c.TextMuted = p.Text, p.TextSecondary, p.TextMuted
	c.Accent, c.Info = p.Accent, p.Info
	c.Success, c.Warning, c.Danger = p.Success, p.Warning, p.Danger
	p = c.derive(dark)
	conform(&p, dark)
	deriveSyntaxExtras(&p)
	return p
}

// derive is c's palette with every color set, before conformance.
func (c SchemeColors) derive(dark bool) Palette {
	content := c.Content
	tint := func(fg color.NRGBA, light, darkT float64) color.NRGBA {
		if dark {
			return Mix(content, fg, darkT)
		}
		return Mix(content, fg, light)
	}
	p := Palette{
		Canvas: c.Canvas, Chrome: c.Chrome, Content: c.Content, Field: c.Field, Raised: c.Raised,
		Text: c.Text, TextSecondary: c.TextSecondary, TextMuted: c.TextMuted,
		TextDisabled: Mix(c.Text, content, 0.62),
		Hover:        wash(c.Text, 0x0d), Pressed: wash(c.Text, 0x1a), Inactive: wash(c.Text, 0x1e), Tint: wash(c.Text, 0x10),
		Lift: Hex("#ffffff"), Inset: wash(c.Text, 0x1a),
		SelectionInactive: Mix(content, c.Text, 0.12),
		Match:             tint(shift(c.Warning, 0.25), 0.55, 0.3),
		CurrentLine:       Mix(content, c.Text, 0.035),
		Divider:           Mix(content, c.Text, 0.12),
		ControlBorder:     Mix(content, c.Text, 0.48),
		Shadow:            color.NRGBA{40, 28, 16, 41},
	}
	if dark {
		p.Shadow = color.NRGBA{0, 0, 0, 128}
		p.Lift, p.Inset = wash(c.Text, 0x18), color.NRGBA{0, 0, 0, 0x48}
	}
	p = withAccent(p, c.Accent, dark)
	p.Success, p.Warning, p.Danger = c.Success, c.Warning, c.Danger
	if c.Info != (color.NRGBA{}) { // withAccent made it the accent
		p.Info = c.Info
		p.InfoTint = tint(c.Info, 0.1, 0.16)
	}
	p.SuccessTint, p.WarningTint, p.DangerTint = tint(c.Success, 0.2, 0.14), tint(c.Warning, 0.2, 0.14), tint(c.Danger, 0.18, 0.14)
	p.Diff = DiffColors{
		Add: tint(c.Success, 0.14, 0.16), AddWord: tint(c.Success, 0.45, 0.38),
		Del: tint(c.Danger, 0.12, 0.16), DelWord: tint(c.Danger, 0.42, 0.36),
		Fold: Mix(content, c.Text, 0.07), Blank: Mix(c.Canvas, content, 0.5),
	}
	y := &p.Syntax
	y.Keyword, y.Control, y.Preprocessor = or(c.Keyword, c.Accent), or(c.Keyword, c.Accent), or(c.Keyword, c.Accent)
	y.Type, y.Builtin, y.Method = or(c.Type, c.Accent), or(c.Type, c.Accent), or(c.Type, c.Accent)
	y.Func = or(c.Function, c.Accent)
	y.Variable, y.Property = c.Text, c.Text
	y.Constant, y.Number = or(c.Constant, c.Number, c.Accent), or(c.Number, c.Constant, c.Accent)
	y.Parameter, y.Attribute, y.Annotation = or(c.Constant, c.Number, c.Text), or(c.Attribute, c.Constant, c.Number, c.Type), y.Constant
	y.String = or(c.String, c.Success)
	y.Escape = or(c.Constant, c.Number, c.Keyword, c.Accent)
	y.Comment, y.DocComment = or(c.Comment, c.TextMuted), or(c.Comment, c.TextMuted)
	y.Operator = or(c.Operator, c.TextSecondary)
	y.Punctuation = Mix(y.Operator, content, 0.3)
	y.Tag = or(c.Tag, c.Danger)
	y.Heading, y.Link = c.Accent, c.Accent
	p.ANSI = c.ansi(dark)
	return p
}

// ansi is the scheme's 16 terminal colors: the statuses and the accent
// as the bright ones are used, text shades for black and white, the
// brights a step lighter in dark and a step darker in light.
func (c SchemeColors) ansi(dark bool) [16]color.NRGBA {
	bright := func(x color.NRGBA) color.NRGBA {
		if dark {
			return shift(x, 0.08)
		}
		return shift(x, -0.05)
	}
	black, white := c.Text, c.Text
	if dark {
		black = Mix(c.Content, c.TextSecondary, 0.4)
	} else {
		white = c.TextSecondary
	}
	magenta := or(c.Keyword, c.Constant, mixHalf(c.Danger, c.Accent))
	cyan := or(c.Type, mixHalf(c.Accent, c.Success))
	return [16]color.NRGBA{
		black, c.Danger, c.Success, c.Warning, c.Accent, magenta, cyan, white,
		c.TextMuted, bright(c.Danger), bright(c.Success), bright(c.Warning), bright(c.Accent), bright(magenta), bright(cyan), c.Text,
	}
}

// conform shifts the palette's text colors (the tints are derive's) in lightness, as little as
// needed, until each pair Check reads passes: on plain surfaces first,
// then on the tints and fills derived from them.
func conform(p *Palette, dark bool) {
	surfaces := []color.NRGBA{p.Chrome, p.Content, p.Raised, p.Field}
	ensureAll := func(fg *color.NRGBA, need float64, bgs ...color.NRGBA) {
		for range 3 {
			for _, bg := range bgs {
				*fg = ensure(*fg, bg, need)
			}
		}
	}
	ensureAll(&p.Text, 4.5, append(surfaces, p.SelectionActive, p.SelectionInactive, p.CurrentLine, p.Diff.Add, p.Diff.Del, p.Diff.AddWord, p.Diff.DelWord, p.Match,
		Over(p.Lift, p.Content), Over(p.Lift, p.Raised), Over(p.Lift, p.Chrome), Over(p.Inset, p.Content), Over(p.Inset, p.Raised), Over(p.Inset, p.Chrome))...)
	ensureAll(&p.TextSecondary, 4.5, append(surfaces, p.Diff.Fold, p.SelectionActive)...)
	ensureAll(&p.TextMuted, 4.5, p.Chrome, p.Content)
	ensureAll(&p.Accent, 4.5, p.Chrome, p.Content, p.Raised)
	p.Focus = p.Accent
	p.AccentHover = shift(p.Accent, -0.06)
	if dark {
		p.AccentHover = shift(p.Accent, 0.06)
	}
	// On the accent and its hover alike: white or near-black, whichever
	// reads better on the worse of the two.
	p.OnAccent = Hex("#ffffff")
	if worst(Hex("#0b1220"), p.Accent, p.AccentHover) > worst(p.OnAccent, p.Accent, p.AccentHover) {
		p.OnAccent = Hex("#0b1220")
	}
	p.AccentHover = ensure(p.AccentHover, p.OnAccent, 4.5) // the label reads on the hover too
	for _, s := range []struct{ fg, tint *color.NRGBA }{{&p.Info, &p.InfoTint}, {&p.Success, &p.SuccessTint}, {&p.Warning, &p.WarningTint}, {&p.Danger, &p.DangerTint}} {
		ensureAll(s.fg, 4.5, p.Chrome, p.Content, *s.tint)
	}
	ensureAll(&p.ControlBorder, 3, p.Field, p.Content, p.Chrome)
	y := &p.Syntax
	ensureAll(&y.Func, 4.5, p.Content, p.CurrentLine, p.Diff.Add, p.Diff.Del)
	for _, s := range []struct {
		fg   *color.NRGBA
		need float64
	}{
		{&y.Keyword, 4.5}, {&y.Control, 4.5}, {&y.Type, 4.5}, {&y.Method, 4.5}, {&y.Variable, 4.5}, {&y.Parameter, 4.5},
		{&y.Property, 4.5}, {&y.Builtin, 4.5}, {&y.Constant, 4.5}, {&y.Number, 4.5}, {&y.String, 4.5}, {&y.Escape, 4.5},
		{&y.Comment, 3}, {&y.DocComment, 3}, {&y.Operator, 4.5}, {&y.Punctuation, 3}, {&y.Tag, 4.5}, {&y.Attribute, 4.5},
		{&y.Preprocessor, 4.5}, {&y.Annotation, 4.5}, {&y.Heading, 4.5}, {&y.Link, 4.5},
	} {
		ensureAll(s.fg, s.need, p.Content, p.CurrentLine, p.Diff.Add, p.Diff.Del)
	}
}

// ensure is fg, or fg shifted in lightness away from bg's in steps, until
// it reads on bg with need or more.
func ensure(fg, bg color.NRGBA, need float64) color.NRGBA {
	if Contrast(fg, bg) >= need {
		return fg
	}
	step := 0.02
	if toOKLab(bg).L >= 0.5 {
		step = -0.02
	}
	for range 50 {
		fg = shift(fg, step)
		if Contrast(fg, bg) >= need {
			break
		}
	}
	return fg
}

// worst is fg's least contrast against bgs.
func worst(fg color.NRGBA, bgs ...color.NRGBA) float64 {
	least := 21.0
	for _, bg := range bgs {
		least = min(least, Contrast(fg, bg))
	}
	return least
}

func wash(c color.NRGBA, alpha uint8) color.NRGBA {
	return color.NRGBA{c.R, c.G, c.B, alpha}
}

func mixHalf(a, b color.NRGBA) color.NRGBA { return Mix(a, b, 0.5) }

// or is the first of cs with a color in it (alpha not zero).
func or(cs ...color.NRGBA) color.NRGBA {
	for _, c := range cs {
		if c != (color.NRGBA{}) {
			return c
		}
	}
	return color.NRGBA{}
}

// normalizeName is a theme's name as ByName and Builtin spell it.
func normalizeName(name string) string { return strings.ToLower(strings.TrimSpace(name)) }
