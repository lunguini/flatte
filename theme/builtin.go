package theme

import "image/color"

// Named is a theme to choose by name.
type Named struct {
	Name    string // as settings spell it (lower case)
	Summary string // a line about it, for a chooser
	Theme   Theme
}

// builtin are the themes Flatte ships: its own, then well-known schemes
// (their published colors, conformed to the contrast checks where those
// fall short), in a chooser's order.
var builtin = []Named{
	{"flatte", "Flatte's own: turquoise controls and pink focus on warm stone", Default()},
	{"solarized", "Ethan Schoonover's low-contrast scheme, light and dark", Scheme{Light: SchemeColors{ //nolint:dupl // a color table, not repeated logic
		Canvas: Hex("#fdf6e3"), Chrome: Hex("#eee8d5"), Content: Hex("#fdf6e3"), Field: Hex("#eee8d5"), Raised: Hex("#fdf6e3"),
		Text: Hex("#586e75"), TextSecondary: Hex("#657b83"), TextMuted: Hex("#839496"), Accent: Hex("#268bd2"),
		Info: Hex("#2aa198"), Success: Hex("#859900"), Warning: Hex("#b58900"), Danger: Hex("#dc322f"),
		Keyword: Hex("#2aa198"), Type: Hex("#b58900"), Function: Hex("#268bd2"), String: Hex("#859900"), Number: Hex("#d33682"), Constant: Hex("#6c71c4"),
		Comment: Hex("#93a1a1"), Operator: Hex("#586e75"), Tag: Hex("#cb4b16"), Attribute: Hex("#d33682"),
	}, Dark: SchemeColors{
		Canvas: Hex("#002b36"), Chrome: Hex("#073642"), Content: Hex("#002b36"), Field: Hex("#073642"), Raised: Hex("#073642"),
		Text: Hex("#93a1a1"), TextSecondary: Hex("#839496"), TextMuted: Hex("#657b83"), Accent: Hex("#268bd2"),
		Info: Hex("#2aa198"), Success: Hex("#859900"), Warning: Hex("#b58900"), Danger: Hex("#dc322f"),
		Keyword: Hex("#2aa198"), Type: Hex("#b58900"), Function: Hex("#268bd2"), String: Hex("#859900"), Number: Hex("#d33682"), Constant: Hex("#6c71c4"),
		Comment: Hex("#586e75"), Operator: Hex("#93a1a1"), Tag: Hex("#cb4b16"), Attribute: Hex("#d33682"),
	}}.Theme()},
	{"gruvbox", "Pavel Pertsev's retro groove: warm, muted, light and dark", Scheme{Light: SchemeColors{ //nolint:dupl // a color table, not repeated logic
		Canvas: Hex("#f9f5d7"), Chrome: Hex("#ebdbb2"), Content: Hex("#fbf1c7"), Field: Hex("#f2e5bc"), Raised: Hex("#fbf1c7"),
		Text: Hex("#3c3836"), TextSecondary: Hex("#665c54"), TextMuted: Hex("#7c6f64"), Accent: Hex("#076678"),
		Info: Hex("#076678"), Success: Hex("#79740e"), Warning: Hex("#b57614"), Danger: Hex("#9d0006"),
		Keyword: Hex("#9d0006"), Type: Hex("#b57614"), Function: Hex("#076678"), String: Hex("#79740e"), Number: Hex("#8f3f71"), Constant: Hex("#8f3f71"),
		Comment: Hex("#928374"), Operator: Hex("#3c3836"), Tag: Hex("#af3a03"), Attribute: Hex("#8f3f71"),
	}, Dark: SchemeColors{
		Canvas: Hex("#1d2021"), Chrome: Hex("#1d2021"), Content: Hex("#282828"), Field: Hex("#3c3836"), Raised: Hex("#3c3836"),
		Text: Hex("#ebdbb2"), TextSecondary: Hex("#bdae93"), TextMuted: Hex("#928374"), Accent: Hex("#83a598"),
		Info: Hex("#83a598"), Success: Hex("#b8bb26"), Warning: Hex("#fabd2f"), Danger: Hex("#fb4934"),
		Keyword: Hex("#fb4934"), Type: Hex("#fabd2f"), Function: Hex("#83a598"), String: Hex("#b8bb26"), Number: Hex("#d3869b"), Constant: Hex("#d3869b"),
		Comment: Hex("#928374"), Operator: Hex("#ebdbb2"), Tag: Hex("#fe8019"), Attribute: Hex("#d3869b"),
	}}.Theme()},
	{"catppuccin", "Pastel comfort: Latte by day, Mocha by night", Scheme{Light: SchemeColors{ //nolint:dupl // a color table, not repeated logic
		Canvas: Hex("#dce0e8"), Chrome: Hex("#e6e9ef"), Content: Hex("#eff1f5"), Field: Hex("#ccd0da"), Raised: Hex("#eff1f5"),
		Text: Hex("#4c4f69"), TextSecondary: Hex("#6c6f85"), TextMuted: Hex("#9ca0b0"), Accent: Hex("#1e66f5"),
		Info: Hex("#1e66f5"), Success: Hex("#40a02b"), Warning: Hex("#df8e1d"), Danger: Hex("#d20f39"),
		Keyword: Hex("#8839ef"), Type: Hex("#df8e1d"), Function: Hex("#1e66f5"), String: Hex("#40a02b"), Number: Hex("#fe640b"), Constant: Hex("#fe640b"),
		Comment: Hex("#9ca0b0"), Operator: Hex("#04a5e5"), Tag: Hex("#e64553"), Attribute: Hex("#fe640b"),
	}, Dark: SchemeColors{
		Canvas: Hex("#11111b"), Chrome: Hex("#181825"), Content: Hex("#1e1e2e"), Field: Hex("#313244"), Raised: Hex("#313244"),
		Text: Hex("#cdd6f4"), TextSecondary: Hex("#a6adc8"), TextMuted: Hex("#6c7086"), Accent: Hex("#89b4fa"),
		Info: Hex("#89b4fa"), Success: Hex("#a6e3a1"), Warning: Hex("#f9e2af"), Danger: Hex("#f38ba8"),
		Keyword: Hex("#cba6f7"), Type: Hex("#f9e2af"), Function: Hex("#89b4fa"), String: Hex("#a6e3a1"), Number: Hex("#fab387"), Constant: Hex("#fab387"),
		Comment: Hex("#6c7086"), Operator: Hex("#89dceb"), Tag: Hex("#eba0ac"), Attribute: Hex("#fab387"),
	}}.Theme()},
	{"islands", "IntelliJ's Islands look: rounded panels on a darker ground, its New UI colors", Scheme{Light: SchemeColors{ //nolint:dupl // a color table, not repeated logic
		Canvas: Hex("#ebecf0"), Chrome: Hex("#ebecf0"), Content: Hex("#ffffff"), Field: Hex("#ffffff"), Raised: Hex("#ffffff"),
		Text: Hex("#080808"), TextSecondary: Hex("#494b57"), TextMuted: Hex("#6c707e"), Accent: Hex("#3574f0"),
		Success: Hex("#208a3c"), Warning: Hex("#a46704"), Danger: Hex("#db3b4b"),
		Keyword: Hex("#0033b3"), Type: Hex("#000000"), Function: Hex("#00627a"), String: Hex("#067d17"), Number: Hex("#1750eb"), Constant: Hex("#871094"),
		Comment: Hex("#8c8c8c"), Operator: Hex("#080808"), Tag: Hex("#0033b3"), Attribute: Hex("#174ad4"),
	}, Dark: SchemeColors{
		Canvas: Hex("#131314"), Chrome: Hex("#131314"), Content: Hex("#1e1f22"), Field: Hex("#2b2d30"), Raised: Hex("#2b2d30"),
		Text: Hex("#dfe1e5"), TextSecondary: Hex("#b4b8bf"), TextMuted: Hex("#868a91"), Accent: Hex("#548af7"),
		Success: Hex("#5fb865"), Warning: Hex("#d6ae58"), Danger: Hex("#f75464"),
		Keyword: Hex("#cf8e6d"), Type: Hex("#bcbec4"), Function: Hex("#56a8f5"), String: Hex("#6aab73"), Number: Hex("#2aacb8"), Constant: Hex("#c77dbb"),
		Comment: Hex("#7a7e85"), Operator: Hex("#bcbec4"), Tag: Hex("#d5b778"), Attribute: Hex("#bababa"),
	}}.Theme()},
	{"neon", "Cyberpunk night: hot pink and cyan on deep purple, a soft glow at the focus", neon()},
	{"cyberpunk", "Dark and cold: acid yellow and electric cyan on near-black steel, sharp corners", cyberpunk()},
	{"blue", "The original blue accent on warm stone", blue()},
}

const rowAlpha = 56 // 22% of 255

// duetRows is the turquoise wash. Light rows take a deeper teal, a little
// stronger: the bright one barely stands off a white surface.
func (p *Palette) duetRows(dark bool) {
	p.RowTint, p.RowEdge = Hex("#009688"), Hex("#007C75")
	p.RowTint.A = 64 // 25% of 255
	if dark {
		p.RowTint, p.RowEdge = Hex("#00DCD6"), Hex("#30C2B8")
		p.RowTint.A = rowAlpha
	}
	p.rowsDerived()
}

// Duet keeps the logo's turquoise on controls and reserves pink for focus
// and accent text.
func duet() Theme {
	t := blue().With(Seeds{Accent: &Pair{Light: Hex("#006E69"), Dark: Hex("#30C2B8")}})
	t.Light.duetRows(false)
	t.Dark.duetRows(true)
	t.Light.AccentFill, t.Dark.AccentFill = t.Light.RowEdge, t.Dark.RowEdge
	t.Dark.AccentHover, t.Dark.OnAccent = Hex("#40D5C9"), Hex("#100C17")
	t.Light.Accent, t.Dark.Accent = Hex("#BF005D"), Hex("#FF589B")
	t.Light.Focus, t.Dark.Focus = Hex("#EF227D"), Hex("#EF227D")
	return t
}

// Builtin are the themes Flatte ships, Flatte's own first.
func Builtin() []Named {
	out := make([]Named, len(builtin))
	copy(out, builtin)
	return out
}

// ByName is the built-in theme name spells ("" is Flatte's own; the case
// does not matter); ok is false for a name Flatte does not know.
func ByName(name string) (Theme, bool) {
	n := normalizeName(name)
	if n == "duet" {
		n = "flatte"
	} // original name of the default palette
	for _, b := range builtin {
		if n == "" && b.Name == "flatte" || b.Name == n {
			return b.Theme, true
		}
	}
	return Theme{}, false
}

// neon is Flatte's cyberpunk scheme: a deep purple-black ground, hot pink
// and cyan accents, code in the same neon hues at the default theme's
// reading contrast, a glow at the focus and the caret, the accent fading
// pink to orchid, and terminal colors tuned to the ground. Neon Day is its
// light twin: the same hues inked deep on a pale lavender.
func neon() Theme {
	t := Scheme{Light: SchemeColors{ //nolint:dupl // a color table, not repeated logic
		Canvas: Hex("#ebe3f7"), Chrome: Hex("#f1eafb"), Content: Hex("#fbf8ff"), Field: Hex("#efe7fa"), Raised: Hex("#ffffff"),
		Text: Hex("#1a0f2e"), TextSecondary: Hex("#3f3160"), TextMuted: Hex("#5a4b7c"), Accent: Hex("#951064"),
		Info: Hex("#00707e"), Success: Hex("#0a7a4c"), Warning: Hex("#8a5a00"), Danger: Hex("#c0153f"),
		Keyword: Hex("#941063"), Type: Hex("#005864"), Function: Hex("#642cb4"), String: Hex("#6b4a00"), Number: Hex("#8d2e00"), Constant: Hex("#8d2e00"),
		Comment: Hex("#564874"), Operator: Hex("#3f3160"), Tag: Hex("#9d1133"), Attribute: Hex("#0a5a44"),
		Glow: Hex("#95106438"), AccentEnd: Hex("#8a2fd0"),
	}, Dark: SchemeColors{
		Canvas: Hex("#0a0612"), Chrome: Hex("#110a1d"), Content: Hex("#160e26"), Field: Hex("#211736"), Raised: Hex("#1d1430"),
		Text: Hex("#f3ecff"), TextSecondary: Hex("#d2c5ec"), TextMuted: Hex("#ae9fcf"), Accent: Hex("#ff72d6"),
		Info: Hex("#3ee6ff"), Success: Hex("#5af5a8"), Warning: Hex("#ffd65c"), Danger: Hex("#ff5c7a"),
		Keyword: Hex("#ff8ade"), Type: Hex("#4deeea"), Function: Hex("#c6a4ff"), String: Hex("#ffe36e"), Number: Hex("#ffa066"), Constant: Hex("#ffa066"),
		Comment: Hex("#ab9bd0"), Operator: Hex("#d2c5ec"), Tag: Hex("#ff7a9b"), Attribute: Hex("#7cf0c8"),
		Glow: Hex("#ff72d666"), AccentEnd: Hex("#c86bff"),
	}}.Theme()
	// Disabled is faint but still read (3:1), as the default's.
	t.Light.TextDisabled, t.Dark.TextDisabled = Mix(t.Light.Text, t.Light.Content, 0.5), Mix(t.Dark.Text, t.Dark.Content, 0.55)
	t.Dark.ANSI = [16]color.NRGBA{
		Hex("#3b2d55"), Hex("#ff5c7a"), Hex("#5af5a8"), Hex("#ffd65c"), Hex("#7b93ff"), Hex("#ff6ad5"), Hex("#4deeea"), Hex("#d9cdf0"),
		Hex("#8f7fb4"), Hex("#ff8aa2"), Hex("#93ffc6"), Hex("#fff09a"), Hex("#a5b5ff"), Hex("#ff9be5"), Hex("#8ff7f4"), Hex("#ffffff"),
	}
	t.Light.ANSI = [16]color.NRGBA{
		Hex("#1a0f2e"), Hex("#c0153f"), Hex("#0a7a4c"), Hex("#8a5a00"), Hex("#2f4fd0"), Hex("#a8106f"), Hex("#006b78"), Hex("#5a4b7c"),
		Hex("#4a3d68"), Hex("#d01e4c"), Hex("#077a50"), Hex("#9a6500"), Hex("#3d5ee0"), Hex("#b8197c"), Hex("#007a88"), Hex("#2a1f40"),
	}
	return t
}

// cyberpunk is a darker, colder cyberpunk than Neon: a near-black
// blue-grey ground whose surfaces are steps of the same steel, acid
// yellow as the accent (its label dark), electric cyan as the second
// voice (info, types and functions), hot magenta for warnings, hot red
// for danger and acid green for success; code in the same neon set at
// the default theme's reading contrast, a yellow glow at the focus and
// the caret, the accent fading yellow to orange, sharper corners, and
// terminal colors tuned to the ground. Its day twin is the same hues
// inked deep on a pale cool grey.
func cyberpunk() Theme {
	t := Scheme{Light: SchemeColors{ //nolint:dupl // a color table, not repeated logic
		Canvas: Hex("#d9dee5"), Chrome: Hex("#e4e8ee"), Content: Hex("#f5f7fa"), Field: Hex("#e8ecf1"), Raised: Hex("#ffffff"),
		Text: Hex("#0a0e14"), TextSecondary: Hex("#2a323e"), TextMuted: Hex("#465160"), Accent: Hex("#005566"), Success: Hex("#0a6b33"), Warning: Hex("#9a0078"), Danger: Hex("#b8001c"),
		Keyword: Hex("#5c4c00"), Type: Hex("#004d5e"), Function: Hex("#004f8f"), String: Hex("#1a5200"), Number: Hex("#8a3300"), Constant: Hex("#8f006f"),
		Comment: Hex("#4c5666"), Operator: Hex("#2a323e"), Tag: Hex("#a3001a"), Attribute: Hex("#6a2c9a"),
		Glow: Hex("#f2e60d80"), AccentEnd: Hex("#1f3fa8"),
	}, Dark: SchemeColors{
		Canvas: Hex("#06080b"), Chrome: Hex("#0a0d12"), Content: Hex("#0e1218"), Field: Hex("#181e27"), Raised: Hex("#141921"),
		Text: Hex("#e6ecf2"), TextSecondary: Hex("#b6c0cc"), TextMuted: Hex("#8a96a6"), Accent: Hex("#f2e60d"),
		Info: Hex("#22e4ff"), Success: Hex("#4dff8a"), Warning: Hex("#ff4fd8"), Danger: Hex("#ff4250"),
		Keyword: Hex("#f2e60d"), Type: Hex("#3ce6ff"), Function: Hex("#7ad4ff"), String: Hex("#a6ff5c"), Number: Hex("#ffa340"), Constant: Hex("#ff6fdf"),
		Comment: Hex("#95a1b1"), Operator: Hex("#b6c0cc"), Tag: Hex("#ff8088"), Attribute: Hex("#c79bff"),
		Glow: Hex("#f2e60d55"), AccentEnd: Hex("#ff9a1f"),
	}}.Theme()
	// Dark yellow is olive, so the dark selection takes the second voice:
	// a deep electric cyan, the yellow kept for buttons and focus.
	t.Dark.SelectionActive = selectionTint(&t.Dark, t.Dark.Info, SelectionContrast, selectionChroma)
	t.Dark.SelectionInactive = selectionTint(&t.Dark, t.Dark.Info, SelectionInactiveContrast, selectionInactiveChroma)
	t.Dark.rowsDerived()                  // a window's rows keep the accent's wash
	t.Radius = Radii{Sm: 2, Md: 3, Lg: 5} // sharper than the default's; the Shape seed still overrides
	t.Light.TextDisabled, t.Dark.TextDisabled = Mix(t.Light.Text, t.Light.Content, 0.5), Mix(t.Dark.Text, t.Dark.Content, 0.55)
	t.Dark.ANSI = [16]color.NRGBA{
		Hex("#2a323e"), Hex("#ff4250"), Hex("#4dff8a"), Hex("#f2e60d"), Hex("#4d9bff"), Hex("#ff4fd8"), Hex("#22e4ff"), Hex("#c9d2dc"),
		Hex("#6e7a8b"), Hex("#ff7a84"), Hex("#8affb3"), Hex("#fff36b"), Hex("#85bcff"), Hex("#ff8ae5"), Hex("#7af0ff"), Hex("#ffffff"),
	}
	t.Light.ANSI = [16]color.NRGBA{
		Hex("#0a0e14"), Hex("#b8001c"), Hex("#0a6b33"), Hex("#6b5800"), Hex("#1f4fc4"), Hex("#9a0078"), Hex("#005f73"), Hex("#465160"),
		Hex("#3a4452"), Hex("#c80a26"), Hex("#08703a"), Hex("#7a6500"), Hex("#2d5ed6"), Hex("#a80a86"), Hex("#006a80"), Hex("#1a212c"),
	}
	return t
}
