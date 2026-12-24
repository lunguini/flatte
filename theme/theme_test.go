package theme

import (
	"image/color"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestDefaultPassesItsOwnCheck(t *testing.T) {
	if problems := Default().Check(); len(problems) != 0 {
		for _, p := range problems {
			t.Error(p)
		}
	}
}

func TestSyntaxColorsMeetContrastInEveryPalette(t *testing.T) {
	wantRoles := []string{
		"Keyword", "Control", "Type", "Func", "Method", "Variable", "Parameter", "Property", "Builtin", "Constant", "Number", "String", "Escape",
		"Comment", "DocComment", "Operator", "Punctuation", "Tag", "Attribute", "Preprocessor", "Annotation", "Heading", "Link",
		"Namespace", "Todo", "Label", "FormatVerb", "StructTag", "TypeParameter",
	}
	fields := reflect.TypeOf(SyntaxColors{})
	if fields.NumField() != len(wantRoles) {
		t.Fatalf("SyntaxColors has %d roles, want %d", fields.NumField(), len(wantRoles))
	}
	for _, role := range wantRoles {
		if _, ok := fields.FieldByName(role); !ok {
			t.Errorf("SyntaxColors has no %s role", role)
		}
	}

	teal := Pair{Light: Hex("#0e7468"), Dark: Hex("#4fd1c0")}
	violet := Pair{Light: Hex("#6d3fd8"), Dark: Hex("#b69bff")}
	graphite := Pair{Light: Hex("#3d4450"), Dark: Hex("#c3c9d3")}
	themes := []struct {
		name  string
		theme Theme
	}{
		{"duet", Default()},
		{"teal", Default().With(Seeds{Accent: &teal})},
		{"violet", Default().With(Seeds{Accent: &violet})},
		{"graphite", Default().With(Seeds{Accent: &graphite})},
	}
	for _, tc := range themes {
		t.Run(tc.name, func(t *testing.T) {
			for _, appearance := range []struct {
				name    string
				palette Palette
			}{{"light", tc.theme.Light}, {"dark", tc.theme.Dark}} {
				t.Run(appearance.name, func(t *testing.T) {
					fields := reflect.TypeOf(appearance.palette.Syntax)
					colors := reflect.ValueOf(appearance.palette.Syntax)
					seen := make(map[color.NRGBA]string, fields.NumField())
					for i := 0; i < fields.NumField(); i++ {
						name := fields.Field(i).Name
						fg := colors.Field(i).Interface().(color.NRGBA)
						if other, ok := seen[fg]; ok {
							t.Errorf("Syntax.%s shares a color with Syntax.%s", name, other)
						}
						seen[fg] = name
						need := 4.5
						if strings.Contains(name, "Comment") || name == "Punctuation" {
							need = 3
						}
						if got := Contrast(fg, appearance.palette.Content); got < need {
							t.Errorf("Syntax.%s on Content is %.2f:1, needs %.1f:1", name, got, need)
						}
					}
				})
			}
		})
	}

	for i := 0; i < fields.NumField(); i++ {
		name := fields.Field(i).Name
		bad := Default()
		reflect.ValueOf(&bad.Dark.Syntax).Elem().Field(i).Set(reflect.ValueOf(bad.Dark.Content))
		want := "Syntax." + name
		found := false
		for _, problem := range bad.Check() {
			if problem.Appearance == "dark" && problem.Fg == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Check did not report low contrast for %s", want)
		}
	}
}

func TestDerivedSyntaxRolesStayDistinctAcrossBuiltins(t *testing.T) {
	for _, named := range Builtin() {
		for _, appearance := range []struct {
			name string
			p    Palette
		}{{"light", named.Theme.Light}, {"dark", named.Theme.Dark}} {
			y := appearance.p.Syntax
			for _, pair := range []struct {
				role string
				got  color.NRGBA
				near []color.NRGBA
			}{
				{"Namespace", y.Namespace, []color.NRGBA{y.Variable, y.Type}},
				{"Todo", y.Todo, []color.NRGBA{y.Comment, y.DocComment}},
				{"Label", y.Label, []color.NRGBA{y.Control, y.Type}},
				{"FormatVerb", y.FormatVerb, []color.NRGBA{y.String, y.Escape}},
				{"StructTag", y.StructTag, []color.NRGBA{y.Attribute, y.Type}},
				{"TypeParameter", y.TypeParameter, []color.NRGBA{y.Type, y.Label}},
			} {
				if !distinctFrom(pair.got, pair.near, 0.07) {
					t.Errorf("%s %s Syntax.%s is too close to a neighboring role", named.Name, appearance.name, pair.role)
				}
			}
		}
		if problems := named.Theme.Check(); len(problems) != 0 {
			t.Errorf("%s: %v", named.Name, problems)
		}
	}
}

func TestContrastMatchesWCAG(t *testing.T) {
	for _, c := range []struct {
		a, b color.NRGBA
		want float64
	}{
		{Hex("#000000"), Hex("#ffffff"), 21},
		{Hex("#ffffff"), Hex("#ffffff"), 1},
		{Hex("#767676"), Hex("#ffffff"), 4.54},
	} {
		if got := Contrast(c.a, c.b); math.Abs(got-c.want) > 0.01 {
			t.Errorf("Contrast(%v, %v) = %.3f, want %.2f", c.a, c.b, got, c.want)
		}
	}
}

func TestHexAndAlpha(t *testing.T) {
	if got := Hex("#1f5fd1"); got != (color.NRGBA{0x1f, 0x5f, 0xd1, 0xff}) {
		t.Fatalf("Hex = %v", got)
	}
	if got := Hex("#1f5fd180"); got.A != 0x80 {
		t.Fatalf("Hex with alpha = %v", got)
	}
	if got := Hex("fff"); got != (color.NRGBA{0xff, 0xff, 0xff, 0xff}) {
		t.Fatalf("short Hex = %v", got)
	}
	// A wash over a surface composes to an opaque color.
	if got := Over(color.NRGBA{0, 0, 0, 0x80}, Hex("#ffffff")); got.A != 0xff || got.R < 0x7e || got.R > 0x80 {
		t.Fatalf("Over = %v", got)
	}
}

func TestDensityAndRoundness(t *testing.T) {
	d := Default()
	c := d.With(Seeds{Density: Compact, Roundness: Square})
	if c.Size.Row >= d.Size.Row || c.Space[2] >= d.Space[2] || c.Radius.Md != 0 {
		t.Fatalf("compact square: size %+v space %v radius %+v", c.Size, c.Space, c.Radius)
	}
	r := d.With(Seeds{Density: Comfortable, Roundness: Round})
	if r.Size.Row <= d.Size.Row || r.Radius.Lg <= d.Radius.Lg {
		t.Fatalf("comfortable round: size %+v radius %+v", r.Size, r.Radius)
	}
	// Regular / Subtle are the defaults: With leaves them as they are.
	if got := d.With(Seeds{}); got.Size != d.Size || got.Radius != d.Radius || got.Space != d.Space {
		t.Fatal("empty seeds changed the theme")
	}
}

func TestAccentSeedDerivesItsFamily(t *testing.T) {
	teal := Pair{Light: Hex("#0e7468"), Dark: Hex("#4fd1c0")}
	th := Default().With(Seeds{Accent: &teal})
	if th.Light.Accent != teal.Light || th.Dark.Accent != teal.Dark {
		t.Fatal("accent not set")
	}
	for _, p := range []Palette{th.Light, th.Dark} {
		if p.Focus != p.Accent || p.AccentHover == p.Accent || p.SelectionActive == Default().Light.SelectionActive {
			t.Fatalf("accent family not derived: %+v", p)
		}
	}
	if problems := th.Check(); len(problems) != 0 {
		t.Fatalf("a reasonable accent fails: %v", problems)
	}
	// A poor accent is reported, with the pair that fails.
	bad := Pair{Light: Hex("#ffe14d"), Dark: Hex("#3a3a3a")}
	problems := Default().With(Seeds{Accent: &bad}).Check()
	if len(problems) == 0 {
		t.Fatal("an unreadable accent passes")
	}
	if problems[0].Fg == "" || problems[0].Bg == "" || problems[0].Ratio >= problems[0].Need {
		t.Fatalf("problem lacks detail: %+v", problems[0])
	}
}

func TestPaletteForAppearance(t *testing.T) {
	d := Default()
	if d.Palette(true) != &d.Dark || d.Palette(false) != &d.Light {
		t.Fatal("Palette picks the wrong appearance")
	}
}

func TestShowcaseAccentsAllPass(t *testing.T) {
	for name, p := range map[string]Pair{
		"blue":     {Hex("#245adb"), Hex("#58a6ff")},
		"royal":    {Hex("#1f5fd1"), Hex("#6ea2ff")},
		"teal":     {Hex("#0e7468"), Hex("#4fd1c0")},
		"violet":   {Hex("#6d3fd8"), Hex("#b69bff")},
		"graphite": {Hex("#3d4450"), Hex("#c3c9d3")},
	} {

		for _, s := range []Seeds{{Accent: &p}, {Accent: &p, Density: Compact, Roundness: Square}} {
			if problems := Default().With(s).Check(); len(problems) != 0 {
				t.Errorf("%s: %v", name, problems)
			}
		}
	}
}

// The default theme reads at IntelliJ New UI levels or above on its
// content surface: body text 7:1 and more (and well above it), secondary
// and muted text 4.5:1 and more, every code color 7:1 (comments 6:1,
// punctuation 4.5:1) on the content and the caret's line, disabled 3:1.
func TestDefaultReadsAtHighContrast(t *testing.T) {
	d := Default()
	readsAtHighContrast(t, d)
	teal := d.With(Seeds{Accent: &Pair{Light: Hex("#0e7468"), Dark: Hex("#4fd1c0")}})
	if r := worst(teal.Light.Syntax.Func, teal.Light.Content, teal.Light.CurrentLine); r < codeContrast {
		t.Errorf("a seeded accent's function color: %.2f:1", r)
	}
}

// Neon and Cyberpunk read as the default does, for hours: the same floors
// in both appearances; their terminal colors read on their content
// surface; they glow at the focus and fade their accent, with the label
// readable all along.
func TestNeonReadsAtHighContrast(t *testing.T) {
	for _, name := range []string{"neon", "cyberpunk"} {
		glowingReadsAtHighContrast(t, name)
	}
	// Cyberpunk's acid-yellow accent carries a dark label, and its corners
	// are sharper than the default's.
	if c, _ := ByName("cyberpunk"); Contrast(c.Dark.OnAccent, Hex("#000000")) > Contrast(c.Dark.OnAccent, Hex("#ffffff")) || c.Radius.Md >= Default().Radius.Md {
		t.Errorf("cyberpunk: label %v on accent %v, radii %v", c.Dark.OnAccent, c.Dark.Accent, c.Radius)
	}
	n, _ := ByName("neon")
	// An accent of the app's own: the glow in it, the fills solid.
	teal := Pair{Light: Hex("#0e7468"), Dark: Hex("#4fd1c0")}
	if s := n.With(Seeds{Accent: &teal}).Dark; s.AccentEnd.A != 0 || s.Glow.A != n.Dark.Glow.A || s.Glow.G != teal.Dark.G {
		t.Errorf("a seeded accent over neon: glow %v, end %v", s.Glow, s.AccentEnd)
	}
	// The default has neither: effects are a theme's choice.
	if d := Default(); d.Dark.Glow.A != 0 || d.Dark.AccentEnd.A != 0 {
		t.Error("the default theme glows")
	}
}

// Check reads OnAccent on a gradient's end.
func TestCheckReadsOnAccentEnd(t *testing.T) {
	d := Default()
	d.Dark.AccentEnd = d.Dark.OnAccent
	found := false
	for _, p := range d.Check() {
		found = found || p.Fg == "OnAccent" && p.Bg == "AccentEnd"
	}
	if !found {
		t.Error("an unreadable accent end passes")
	}
}

// glowingReadsAtHighContrast checks a glowing built-in theme by name.
func glowingReadsAtHighContrast(t *testing.T, theme string) {
	t.Helper()
	n, ok := ByName(theme)
	if !ok {
		t.Fatalf("no %s theme", theme)
	}
	readsAtHighContrast(t, n)
	if problems := n.Check(); len(problems) != 0 {
		t.Errorf("%s: %v", theme, problems)
	}
	for name, p := range map[string]Palette{"light": n.Light, "dark": n.Dark} {
		for i, c := range p.ANSI[1:] {
			if i+1 == 8 && name == "dark" { // bright black: a dim grey, but still read
				if r := Contrast(c, p.Content); r < 3 {
					t.Errorf(theme+" %s ANSI %d: %.2f:1, want 3", name, i+1, r)
				}
				continue
			}
			if r := Contrast(c, p.Content); r < 4.5 {
				t.Errorf(theme+" %s ANSI %d: %.2f:1, want 4.5", name, i+1, r)
			}
		}
		if p.Glow.A == 0 || p.Glow.A == 0xff || p.AccentEnd.A != 0xff {
			t.Errorf(theme+" %s: glow %v, accent end %v", name, p.Glow, p.AccentEnd)
		}
		if r := Contrast(p.OnAccent, p.AccentEnd); r < 4.5 {
			t.Errorf(theme+" %s: OnAccent on AccentEnd %.2f:1", name, r)
		}
	}
}

// readsAtHighContrast checks th at the default's reading floors: body text
// 14:1, secondary 8.5:1, muted 6:1, disabled 3:1, every code color 7:1
// (comments 6:1, doc comments 5.5:1, punctuation 4.5:1) on the content
// and the caret's line.
func readsAtHighContrast(t *testing.T, th Theme) {
	t.Helper()
	for name, p := range map[string]*Palette{"light": &th.Light, "dark": &th.Dark} {
		need := func(what string, fg color.NRGBA, min float64, bgs ...color.NRGBA) {
			t.Helper()
			if r := worst(fg, bgs...); r < min {
				t.Errorf("%s %s: %.2f:1, want %.1f", name, what, r, min)
			}
		}
		code := []color.NRGBA{p.Content, p.CurrentLine}
		need("Text", p.Text, 14, p.Content)
		need("TextSecondary", p.TextSecondary, 8.5, p.Content, p.Chrome)
		need("TextMuted", p.TextMuted, 6, p.Content, p.Chrome)
		need("TextDisabled", p.TextDisabled, 3, p.Content, p.Chrome)
		y := p.Syntax
		for what, c := range map[string]color.NRGBA{"Keyword": y.Keyword, "Control": y.Control, "Type": y.Type, "Func": y.Func, "Method": y.Method,
			"Variable": y.Variable, "Parameter": y.Parameter, "Property": y.Property, "Builtin": y.Builtin, "Constant": y.Constant,
			"Number": y.Number, "String": y.String, "Escape": y.Escape, "Operator": y.Operator, "Tag": y.Tag, "Attribute": y.Attribute,
			"Preprocessor": y.Preprocessor, "Annotation": y.Annotation, "Heading": y.Heading, "Link": y.Link} {
			need(what, c, 7, code...)
		}
		need("Comment", y.Comment, 6, code...)
		need("DocComment", y.DocComment, 5.5, code...)
		need("Punctuation", y.Punctuation, 4.5, code...)
	}
}

// Selection is one role, the accent's tint (or Info's, a theme's choice), in every built-in theme and
// appearance and with a seeded accent, and is seen: the focused selection
// stands off every surface a selected row sits on (the content, the
// chrome, a popover, a tinted card) by SelectionContrast with Text still
// at 4.5:1 on it; the unfocused one by SelectionInactiveContrast. The
// unfocused one is a calmer step of the same accent, not a grey: it keeps
// most of the focused one's chroma (inactiveChromaShare) and differs from
// it by lightness, the focused one still visibly stronger (1.15:1
// between them, further from the content).
func TestSelectionIsOneVisibleAccentRole(t *testing.T) {
	themes := map[string]Theme{}
	for _, n := range Builtin() {
		themes[n.Name] = n.Theme
	}
	for name, a := range map[string]Pair{
		"teal": {Hex("#0e7468"), Hex("#4fd1c0")}, "violet": {Hex("#6d3fd8"), Hex("#b69bff")}, "graphite": {Hex("#3d4450"), Hex("#c3c9d3")},
	} {
		themes["seeded "+name] = Default().With(Seeds{Accent: &a})
	}
	for name, th := range themes {
		for _, a := range []struct {
			name string
			p    Palette
		}{{"light", th.Light}, {"dark", th.Dark}} {
			checkSelection(t, name+" "+a.name, a.p)
		}
	}
}

// inactiveChromaShare is the least share of the focused selection's
// OKLab chroma the unfocused one keeps: about 70%, less a little for the
// sRGB gamut, which caps a pale blue's chroma in a light palette.
const inactiveChromaShare = 0.68

func checkSelection(t *testing.T, name string, p Palette) {
	t.Helper()
	surfaces := map[string]color.NRGBA{"Content": p.Content, "Chrome": p.Chrome, "Raised": p.Raised, "card": Over(p.Tint, p.Content)}
	for what, c := range map[string]color.NRGBA{"SelectionActive": p.SelectionActive, "SelectionInactive": p.SelectionInactive} {
		need := SelectionContrast
		if what == "SelectionInactive" {
			need = SelectionInactiveContrast
		}
		for sn, s := range surfaces {
			if r := Contrast(c, s); r < need {
				t.Errorf("%s: %s on %s is %.2f:1, want %.2f", name, what, sn, r, need)
			}
		}
		if r := Contrast(p.Text, c); r < 4.5 {
			t.Errorf("%s: Text on %s is %.2f:1", name, what, r)
		}
		// One hue: the accent's, or the second voice's (Info) where a
		// theme puts its selection there (Cyberpunk's dark yellow would be
		// olive).
		if d := min(hueOff(c, p.Accent), hueOff(c, p.Info)); d > hueSlack {
			t.Errorf("%s: %s %v is not the accent's or Info's tint (%.2f rad off its hue)", name, what, c, d)
		}
	}
	toContent := func(c color.NRGBA) float64 { return okDist(c, p.Content) }
	if in, act := toContent(p.SelectionInactive), toContent(p.SelectionActive); in >= act {
		t.Errorf("%s: unfocused selection %.3f from the content, focused %.3f: want a quieter step", name, in, act)
	}
	if in, act := chroma(p.SelectionInactive), chroma(p.SelectionActive); in < inactiveChromaShare*act {
		t.Errorf("%s: unfocused selection's chroma %.3f is %.0f%% of the focused one's %.3f: want %.0f%%, the accent not a grey", name, in, 100*in/act, act, 100*inactiveChromaShare)
	}
	if r := Contrast(p.SelectionActive, p.SelectionInactive); r < 1.15 {
		t.Errorf("%s: focused and unfocused selection are %.2f:1 apart, want 1.15", name, r)
	}
}

// chroma is c's OKLab chroma.
func chroma(c color.NRGBA) float64 { o := toOKLab(c); return math.Hypot(o.a, o.b) }

// hueSlack is how far a tint's OKLab hue may turn from its accent's:
// 8-bit rounding and the sRGB gamut bend a pale tint's hue a little.
const hueSlack = 0.2

// hueOff is the angle, in radians, between a's and b's OKLab hues.
func hueOff(a, b color.NRGBA) float64 {
	x, y := toOKLab(a), toOKLab(b)
	d := math.Abs(math.Atan2(x.b, x.a) - math.Atan2(y.b, y.a))
	if d > math.Pi {
		d = 2*math.Pi - d
	}
	return d
}

func okDist(a, b color.NRGBA) float64 {
	x, y := toOKLab(a), toOKLab(b)
	return math.Sqrt((x.L-y.L)*(x.L-y.L) + (x.a-y.a)*(x.a-y.a) + (x.b-y.b)*(x.b-y.b))
}

// At every density a control's label inset is 1.25 to 1.4 times the room
// above and below its label (a 13pt line is about 1.2 em), not twice it;
// and a row's own inset (a step) is at least the inset that stands its
// selection off a card's or a popover's edge (MenuInset), so its text is
// never closer to the selection's edge than the selection is to the
// card's.
func TestInsetsKeepTheirProportions(t *testing.T) {
	for _, d := range []struct {
		name string
		th   Theme
	}{{"regular", Default()}, {"compact", Default().With(Seeds{Density: Compact})}, {"comfortable", Default().With(Seeds{Density: Comfortable})}} {
		s := d.th.Size
		vertical := (s.Control - 1.2*d.th.Type.Body.Size) / 2
		if r := s.ControlInset / vertical; r < 1.25 || r > 1.4 {
			t.Errorf("%s: control inset %.0f is %.2f times the %.1f above and below the label, want 1.25–1.4", d.name, s.ControlInset, r, vertical)
		}
		if step := d.th.Space[1]; step < s.MenuInset {
			t.Errorf("%s: a row's inset %.0f is less than the card inset %.0f", d.name, step, s.MenuInset)
		}
	}
}

// The accent's fill carries a white label wherever white reads on its
// hue a step deeper (a light accent in dark), and a dark one where the
// fill would go muddy (a grey or warm accent): on the fill at rest,
// hovered and pressed, in every built-in theme, accent and appearance.
// Light keeps its accent as the fill.
func TestAccentFillLabelReads(t *testing.T) {
	accents := map[string]*Pair{
		"own":      nil,
		"royal":    {Hex("#1f5fd1"), Hex("#6ea2ff")},
		"teal":     {Hex("#0e7468"), Hex("#4fd1c0")},
		"violet":   {Hex("#6d3fd8"), Hex("#b69bff")},
		"graphite": {Hex("#3d4450"), Hex("#c3c9d3")},
	}
	// The dark label stays on the dark fills of a grey or warm accent.
	darkLabel := map[string]bool{"cyberpunk/own": true, "gruvbox/own": true}
	for _, b := range Builtin() {
		for an, a := range accents {
			th := b.Theme
			if a != nil {
				th = th.With(Seeds{Accent: a})
			}
			for _, ap := range []struct {
				name string
				p    Palette
				dark bool
			}{{"light", th.Light, false}, {"dark", th.Dark, true}} {
				p, name := ap.p, b.Name+"/"+an+"/"+ap.name
				fill := p.Fill()
				for bg, c := range map[string]color.NRGBA{"fill": fill, "hover": p.AccentHover, "hover wash": Over(p.Hover, fill), "pressed wash": Over(p.Pressed, fill), "inset": Over(p.Inset, fill)} {
					if r := Contrast(p.OnAccent, c); r < 4.5 {
						t.Errorf("%s: OnAccent on the %s is %.2f:1", name, bg, r)
					}
				}
				if b.Name == "flatte" && a == nil {
					if fill != p.RowEdge || fill == p.Accent || (p.OnAccent == onFillLight) == ap.dark {
						t.Errorf("%s: expected turquoise controls and distinct pink accent, got %+v on %+v", name, p.OnAccent, fill)
					}
					continue
				}
				if !ap.dark {
					if fill != p.Accent {
						t.Errorf("%s: fill %v, want the accent %v", name, fill, p.Accent)
					}
					continue
				}
				wantDark := darkLabel[b.Name+"/"+an] || an == "graphite"
				if white := p.OnAccent == onFillLight; white == wantDark {
					t.Errorf("%s: label %v on fill %v (accent %v): want dark %v", name, p.OnAccent, fill, p.Accent, wantDark)
				}
				fo, ao := toOKLab(fill), toOKLab(p.Accent)
				dh := math.Abs(math.Atan2(fo.b, fo.a) - math.Atan2(ao.b, ao.a))
				hue := min(dh, 2*math.Pi-dh) <= 0.12
				if wantDark { // the accent, or a step lighter for its pressed inset
					if fo.L < ao.L || fo.L-ao.L > 0.1 || !hue {
						t.Errorf("%s: a dark label's fill %v, want the accent %v or a step lighter", name, fill, p.Accent)
					}
					continue
				}
				// Deeper, the same hue, and as vivid as sRGB holds there.
				vivid := min(chroma(p.Accent), chroma(vivid(ao, fo.L, 1)))
				if fo.L >= ao.L || ao.L-fo.L > fillMaxDrop+0.01 || !hue || chroma(fill) < vivid-0.005 {
					t.Errorf("%s: fill %v (L %.2f C %.3f) from accent %v (L %.2f C %.3f): want deeper, same hue, as vivid", name, fill, fo.L, chroma(fill), p.Accent, ao.L, chroma(p.Accent))
				}
			}
		}
	}
}

func TestRowTintReadability(t *testing.T) {
	for _, n := range Builtin() {
		for _, p := range []Palette{n.Theme.Light, n.Theme.Dark} {
			for _, surface := range []color.NRGBA{p.Content, p.Chrome, p.Raised, Over(p.Tint, p.Content)} {
				bg := Over(p.RowTint, surface)
				if r := Contrast(p.Text, bg); r < 4.5 {
					t.Errorf("%s row text contrast %.2f", n.Name, r)
				}
			}
		}
	}
}

func TestDuetDefault(t *testing.T) {
	d, ok := ByName("duet")
	if !ok || Default() != d {
		t.Fatal("default should use Duet")
	}
}

// Blue's selected rows and their edge are its own accent's, as every
// single-accent theme's are, not Duet's turquoise.
func TestBlueRowsAreBlue(t *testing.T) {
	b, ok := ByName("blue")
	if !ok {
		t.Fatal("no blue theme")
	}
	for _, p := range []Palette{b.Light, b.Dark} {
		tint := p.RowTint
		tint.A = 0xff
		if tint != p.Accent || p.RowTint.A != rowAlpha || p.RowEdge != p.Accent {
			t.Errorf("row tint %v, edge %v, want the accent %v", p.RowTint, p.RowEdge, p.Accent)
		}
	}
}

// RowFill is what a window draws: the derived wash, unless the app set
// its own selection color and left the wash alone.
func TestRowFillFollowsTheAppsSelection(t *testing.T) {
	own, wash := Hex("#ffcc00"), Hex("#ff000080")
	half := func(c color.NRGBA) color.NRGBA { c.A /= 2; return c }
	for _, n := range Builtin() {
		for _, base := range []Palette{n.Theme.Light, n.Theme.Dark} {
			for _, c := range []struct {
				name             string
				edit             func(*Palette)
				active, inactive color.NRGBA
			}{
				{"as derived", func(*Palette) {}, base.RowTint, half(base.RowTint)},
				{"own active", func(p *Palette) { p.SelectionActive = own }, own, base.SelectionInactive},
				{"own inactive", func(p *Palette) { p.SelectionInactive = own }, base.RowTint, own},
				{"own tint", func(p *Palette) { p.RowTint = wash }, wash, half(wash)},
				{"own tint and active", func(p *Palette) { p.RowTint, p.SelectionActive = wash, own }, wash, half(wash)},
				{"no tint", func(p *Palette) { p.RowTint = color.NRGBA{} }, base.SelectionActive, base.SelectionInactive},
			} {
				p := base
				c.edit(&p)
				if a, i := p.RowFill(true), p.RowFill(false); a != c.active || i != c.inactive {
					t.Errorf("%s, %s: %v and %v, want %v and %v", n.Name, c.name, a, i, c.active, c.inactive)
				}
			}
		}
	}
	seeded := Default().With(Seeds{Accent: &Pair{Light: Hex("#6d3fd8"), Dark: Hex("#b69bff")}})
	if got := seeded.Light.RowFill(true); got != seeded.Light.RowTint {
		t.Errorf("a seeded accent draws %v, want its wash %v", got, seeded.Light.RowTint)
	}
	if p := (Palette{SelectionActive: own}); p.RowFill(true) != own {
		t.Error("a palette built field by field lost its selection")
	}
}

// Check reads the rows a window draws: text on the wash, and the edge
// that marks the focused one.
func TestCheckReadsTheDrawnRows(t *testing.T) {
	has := func(th Theme, fg, bg string) bool {
		for _, p := range th.Check() {
			if p.Appearance == "light" && p.Fg == fg && strings.HasPrefix(p.Bg, bg) {
				return true
			}
		}
		return false
	}
	th := Default()
	th.Light.RowTint = Hex("#000000d0")
	if !has(th, "Text", "focused row over ") || !has(th, "TextSecondary", "focused row over ") {
		t.Errorf("unreadable text on a dark wash not reported: %v", th.Check())
	}
	th = Default()
	th.Light.RowEdge = Mix(th.Light.Content, th.Light.Text, 0.1)
	if !has(th, "RowEdge", "Content") {
		t.Errorf("a faint edge not reported: %v", th.Check())
	}
	th.HideSelectionEdge = true
	if has(th, "RowEdge", "") {
		t.Error("a hidden edge reported")
	}
}

// The default theme's washes stand off their surface by what the docs of
// SelectionContrast say, which is less than the opaque colors' floor: a
// change to the wash changes the docs.
func TestDefaultRowWashContrastIsAsDocumented(t *testing.T) {
	d := Default()
	for _, c := range []struct {
		name             string
		p                Palette
		focus, unfocused float64
	}{{"light", d.Light, 1.36, 1.16}, {"dark", d.Dark, 1.62, 1.25}} {
		for _, r := range []struct {
			focused bool
			want    float64
		}{{true, c.focus}, {false, c.unfocused}} {
			if got := Contrast(Over(c.p.RowFill(r.focused), c.p.Content), c.p.Content); math.Abs(got-r.want) > 0.006 {
				t.Errorf("%s focused=%v: %.3f:1 on content, documented %.2f", c.name, r.focused, got, r.want)
			}
		}
	}
}

// Heights that hold text follow it: at the default text nothing moves in
// any density, and larger text keeps its line and the design's smallest
// margin, a bar and a header still clearing a control.
func TestSizesFitTheText(t *testing.T) {
	for _, d := range []Density{Regular, Compact, Comfortable} {
		s := Default().With(Seeds{Density: d}).Size
		if got := s.Fit(19); got != s {
			t.Errorf("density %v: the default text moved %+v to %+v", d, s, got)
		}
		for _, line := range []float64{22, 26} {
			got := s.Fit(line)
			for name, h := range map[string][3]float64{
				"row": {got.Row, s.Row, line + 2}, "menu row": {got.MenuRow, s.MenuRow, line + 6}, "control": {got.Control, s.Control, line + 8},
				"tab": {got.Tab, s.Tab, line + 12}, "bar": {got.Bar, s.Bar, got.Control + 8}, "header": {got.Header, s.Header, got.Control + 14},
			} {
				if h[0] != max(h[1], h[2]) {
					t.Errorf("density %v line %v: %s %v, was %v, needs %v", d, line, name, h[0], h[1], h[2])
				}
			}
			if got.Line != line || got.Icon != s.Icon || got.MenuInset != s.MenuInset || got.CardInset != s.CardInset {
				t.Errorf("density %v line %v: %+v", d, line, got)
			}
		}
	}
	if got := (Sizes{}).Fit(19); got.Row != regularSizes.Row || got.Header != regularSizes.Header {
		t.Errorf("sizes not set: %+v, want the regular heights", got)
	}
	s := regularSizes
	for _, line := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if got := s.Fit(line); got != s {
			t.Errorf("line %v changed the sizes: %+v", line, got)
		}
	}
}
