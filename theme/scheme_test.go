package theme

import (
	"image/color"
	"testing"
)

// Every built-in scheme passes the contrast checks on both appearances,
// with Flatte's type scale, sizes and radii (Cyberpunk's corners its own,
// sharper), and a full accent family,
// statuses with tints, diff fills, syntax and ANSI.
func TestBuiltinSchemesPassCheck(t *testing.T) {
	b := Builtin()
	if len(b) < 4 || b[0].Name != "flatte" || b[0].Summary == "" {
		t.Fatalf("built-ins: %+v", names(b))
	}
	for _, n := range b {
		th := n.Theme
		if problems := th.Check(); len(problems) != 0 {
			t.Errorf("%s: %v", n.Name, problems)
		}
		if th.Type != Default().Type || th.Space != Default().Space || th.Size != Default().Size || th.Radius != Default().Radius && n.Name != "cyberpunk" {
			t.Errorf("%s: a scheme keeps Flatte's type, space, sizes and radii", n.Name)
		}
		for _, p := range []Palette{th.Light, th.Dark} {
			if p.Chrome == p.Content { // panes on the ground would not stand out
				t.Errorf("%s: chrome and content are one color", n.Name)
			}
			for _, c := range []color.NRGBA{p.Accent, p.AccentHover, p.Focus, p.SelectionActive, p.InfoTint, p.SuccessTint, p.WarningTint, p.DangerTint, p.Diff.Add, p.Diff.AddWord, p.Diff.Del, p.Diff.DelWord, p.Diff.Fold, p.Diff.Blank, p.Match, p.CurrentLine, p.Divider, p.ControlBorder, p.Shadow, p.Syntax.Func, p.Syntax.Comment, p.Syntax.Link, p.ANSI[4], p.ANSI[13]} {
				if c.A == 0 {
					t.Errorf("%s: a derived color is unset", n.Name)
				}
			}
		}
	}
}

// A scheme's own colors are kept where they pass, and shifted in lightness
// only as far as a check needs: text on its surface, the accent as text.
func TestSchemeConformsLowContrast(t *testing.T) {
	s := Scheme{Light: SchemeColors{
		Canvas: Hex("#ffffff"), Chrome: Hex("#f4f4f4"), Content: Hex("#ffffff"), Field: Hex("#ffffff"), Raised: Hex("#ffffff"),
		Text: Hex("#aaaaaa"), TextSecondary: Hex("#bbbbbb"), TextMuted: Hex("#cccccc"), Accent: Hex("#ff0000"),
		Info: Hex("#ff0000"), Success: Hex("#00ff00"), Warning: Hex("#ffff00"), Danger: Hex("#ff00ff"),
	}}
	th := s.Theme()
	if problems := th.Check(); len(problems) != 0 {
		t.Fatalf("conformed scheme: %v", problems)
	}
	if r := Contrast(th.Light.Text, th.Light.Content); r < 4.5 || th.Light.Text == s.Light.Text {
		t.Errorf("text kept at %.2f:1", r)
	}
	if Contrast(th.Light.Accent, th.Light.Raised) < 4.5 || th.Light.Accent == s.Light.Accent {
		t.Error("the accent as text was not shifted to pass")
	}
	// What passes is kept: the surfaces.
	if th.Light.Chrome != s.Light.Chrome {
		t.Error("a surface was changed")
	}
	// Seeds still apply on top: density, roundness, an accent of the app's own.
	d := th.With(Seeds{Density: Compact, Roundness: Round, Accent: &Pair{Light: Hex("#245adb"), Dark: Hex("#58a6ff")}})
	if d.Size != compactSizes || d.Radius != roundRadii || d.Light.Accent != Hex("#245adb") {
		t.Errorf("seeds on a scheme: %+v", d.Size)
	}
}

func names(b []Named) []string {
	var out []string
	for _, n := range b {
		out = append(out, n.Name)
	}
	return out
}

// A scheme's own Info is its own, not the accent: Solarized's is cyan.
func TestSchemeKeepsItsInfo(t *testing.T) {
	th, _ := ByName("solarized")
	if th.Light.Info == th.Light.Accent || th.Dark.Info == th.Dark.Accent {
		t.Error("a scheme's Info became its accent")
	}
}

// What is derived from a color conform shifted is derived from the
// shifted one: the selection is a tint of the accent as it reads.
func TestSchemeDerivesFromShiftedColors(t *testing.T) {
	s := Scheme{Light: SchemeColors{
		Canvas: Hex("#ffffff"), Chrome: Hex("#f4f4f4"), Content: Hex("#ffffff"), Field: Hex("#ffffff"), Raised: Hex("#ffffff"),
		Text: Hex("#aaaaaa"), TextSecondary: Hex("#bbbbbb"), TextMuted: Hex("#cccccc"), Accent: Hex("#88aaff"),
		Success: Hex("#00ff00"), Warning: Hex("#ffff00"), Danger: Hex("#ff00ff"),
	}}
	p := s.Theme().Light
	if p.Accent == s.Light.Accent {
		t.Fatal("the pale accent was not shifted")
	}
	if want := selectionTint(&p, p.Accent, SelectionContrast, selectionChroma); p.SelectionActive != want {
		t.Errorf("selection %v is not drawn from the shifted accent %v (want %v)", p.SelectionActive, p.Accent, want)
	}
	// The status may move again against its own tint, but the tint is not
	// the raw neon one.
	if raw := Mix(p.Content, s.Light.Success, 0.2); p.SuccessTint == raw {
		t.Error("the success tint is drawn from the unshifted success")
	}
}

func TestByName(t *testing.T) {
	for _, n := range []string{"", "flatte", " Flatte "} {
		if th, ok := ByName(n); !ok || th != Default() {
			t.Errorf("ByName(%q) is not the default", n)
		}
	}
	if th, ok := ByName("GRUVBOX"); !ok || th == Default() {
		t.Error("ByName is not case-blind")
	}
	if _, ok := ByName("nope"); ok {
		t.Error("an unknown name was found")
	}
}

// A scheme and seeds set the window effects themselves: a glow and an
// accent fade, conformed so the accent's label reads along the fade.
func TestSchemeAndSeedsSetEffects(t *testing.T) {
	c := Default().Dark
	dark := SchemeColors{Canvas: c.Canvas, Chrome: c.Chrome, Content: c.Content, Field: c.Field, Raised: c.Raised,
		Text: c.Text, TextSecondary: c.TextSecondary, TextMuted: c.TextMuted, Accent: c.Accent,
		Success: c.Success, Warning: c.Warning, Danger: c.Danger,
		Glow: Hex("#ff00ff66"), AccentEnd: c.OnAccent} // a fade the label cannot read on
	th := Scheme{Dark: dark}.Theme()
	if th.Dark.Glow != Hex("#ff00ff66") || th.Dark.AccentEnd.A == 0 {
		t.Fatalf("glow %v, accent end %v", th.Dark.Glow, th.Dark.AccentEnd)
	}
	for _, p := range th.Check() {
		if p.Fg == "OnAccent" {
			t.Errorf("not conformed: %v", p)
		}
	}
	if th := (Scheme{Dark: SchemeColors{Content: c.Content, Text: c.Text, Accent: c.Accent}}).Theme(); th.Dark.Glow.A != 0 || th.Dark.AccentEnd.A != 0 {
		t.Error("a scheme without effects has some")
	}

	glow, end := Pair{Light: Hex("#0000ff33"), Dark: Hex("#00ffff55")}, Pair{Light: Hex("#5020a0"), Dark: Hex("#a070ff")}
	teal := Pair{Light: Hex("#0e7468"), Dark: Hex("#4fd1c0")}
	s := Default().With(Seeds{Accent: &teal, Glow: &glow, AccentEnd: &end})
	if s.Light.Glow != glow.Light || s.Dark.Glow != glow.Dark || s.Light.AccentEnd != end.Light || s.Dark.AccentEnd != end.Dark {
		t.Errorf("seeded effects: light %v %v, dark %v %v", s.Light.Glow, s.Light.AccentEnd, s.Dark.Glow, s.Dark.AccentEnd)
	}
}
