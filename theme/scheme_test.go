package theme

import (
	"image/color"
	"testing"
)

// Every built-in scheme passes the contrast checks on both appearances,
// with Flatte's type scale, sizes and radii, and a full accent family,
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
		if th.Type != Default().Type || th.Space != Default().Space || th.Size != Default().Size || th.Radius != Default().Radius {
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
	if want := Mix(p.Content, p.Accent, 0.16); p.SelectionActive != want {
		t.Errorf("selection %v is not drawn from the shifted accent (%v)", p.SelectionActive, want)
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
