package theme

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
	{"flatte", "Flatte's own: warm stone surfaces and a modern blue", Default()},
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
	for _, b := range builtin {
		if n == "" && b.Name == "flatte" || b.Name == n {
			return b.Theme, true
		}
	}
	return Theme{}, false
}
