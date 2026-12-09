package layout

import (
	"image/color"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/lunguini/flatte/theme"
)

func withCellTheme(t *testing.T, p *theme.Palette) {
	t.Helper()
	UseCellTheme(p)
	t.Cleanup(func() { UseCellTheme(nil) })
}

func TestThemedCellsResolveRoles(t *testing.T) {
	d := theme.Default()
	withCellTheme(t, &d.Dark)
	// A caption: upper case, bold, in TextMuted (#999288 = 153;146;136).
	out := TextStyle{Role: TextCaption}.Render("files")
	if !strings.Contains(out, "FILES") || !strings.Contains(out, "38;2;153;146;136") || !strings.Contains(out, "1") {
		t.Fatalf("caption: %q", out)
	}
	// A color role wins over the text role's color; Fg wins over both.
	if out := (TextStyle{Role: TextMeta, Color: ColorWarning}).Render("x"); !strings.Contains(out, "38;2;227;168;59") {
		t.Fatalf("warning meta: %q", out)
	}
	// A fill paints its background in cells.
	content, _ := SolveAndCompose(Row{NodeBase: NodeBase{W: Fixed(4), H: Fixed(1), Box: Box{Fill: FillChrome}}, Children: []Node{Label{Text: "ab"}}}, 4, 1)
	if !strings.Contains(content, "48;2;22;21;19") { // Chrome #161513
		t.Fatalf("chrome fill: %q", content)
	}
	// A translucent fill composes over the content surface.
	if b := cellBox(Box{Fill: FillPressed}); b.Background == nil {
		t.Fatal("pressed fill has no background")
	} else if _, _, _, a := b.Background.RGBA(); a != 0xffff {
		t.Fatalf("pressed fill is not opaque: alpha %x", a)
	}
}

func TestUnthemedCellsKeepTheTerminalsColors(t *testing.T) {
	UseCellTheme(nil)
	if out := (TextStyle{Role: TextSubtle}).Render("x"); !strings.Contains(out, "38;5;244") {
		t.Fatalf("subtle without a theme: %q", out)
	}
	content, _ := SolveAndCompose(Row{NodeBase: NodeBase{W: Fixed(4), H: Fixed(1), Box: Box{Fill: FillChrome}}, Children: []Node{Label{Text: "ab"}}}, 4, 1)
	if strings.Contains(content, "48;2") {
		t.Fatalf("a fill painted without a theme: %q", content)
	}
}

func TestFillColorCoversEveryRole(t *testing.T) {
	d := theme.Default()
	for f := FillSurface; f <= FillTint; f++ {
		if _, ok := FillColor(&d.Light, f); !ok {
			t.Errorf("fill %d has no color", f)
		}
	}
	if _, ok := FillColor(&d.Light, FillNone); ok {
		t.Error("FillNone has a color")
	}
}

// Without a theme, color roles draw in the terminal's own palette, so a
// warning or a match keeps its color in an unthemed terminal.
func TestUnthemedCellsKeepColorRoles(t *testing.T) {
	for c, want := range map[TextColor]string{ColorWarning: "33", ColorDanger: "31", ColorSuccess: "32", ColorInfo: "34", ColorAccent: "34", ColorSecondary: "38;5;244"} {
		if out := (TextStyle{Color: c}).Render("x"); !strings.Contains(out, "\x1b["+want+"m") && !strings.Contains(out, ";"+want+"m") {
			t.Errorf("role %d: %q, want SGR %s", c, out, want)
		}
	}
	if out := (TextStyle{Color: ColorPrimary}).Render("x"); out != "x" {
		t.Errorf("primary text is styled: %q", out)
	}
}

// FillShade lifts the chrome under it toward white, and text still reads
// on the island it makes.
func TestFillShadeKeepsTextReadable(t *testing.T) {
	d := theme.Default()
	for name, c := range map[string]struct {
		p *theme.Palette
		a uint8
	}{"light": {&d.Light, ShadeLight}, "dark": {&d.Dark, ShadeDark}} {
		got, ok := FillColor(c.p, FillShade)
		if !ok || got != (color.NRGBA{0xff, 0xff, 0xff, c.a}) {
			t.Fatalf("%s: %v %v", name, got, ok)
		}
		on := theme.Mix(c.p.Chrome, color.NRGBA{0xff, 0xff, 0xff, 0xff}, float64(c.a)/255)
		black := color.NRGBA{A: 0xff}
		if theme.Contrast(on, black) <= theme.Contrast(c.p.Chrome, black) {
			t.Errorf("%s: the island is no lighter than the ground", name)
		}
		for what, fg := range map[string]color.NRGBA{"text": c.p.Text, "secondary": c.p.TextSecondary, "muted": c.p.TextMuted, "accent": c.p.Accent} {
			if r := theme.Contrast(fg, on); r < 4.5 {
				t.Errorf("%s %s: contrast %.2f", name, what, r)
			}
		}
	}
}

// A caption is upper case in cells, where it cannot be set smaller, and as
// written where type has sizes: a point scene measures and draws "Files".
func TestCaptionCaseByHost(t *testing.T) {
	caption := TextStyle{Role: TextCaption}
	root := Col{Children: []Node{
		Label{NodeBase: NodeBase{ID: "plain"}, Text: "Files", Style: caption},
		Label{NodeBase: NodeBase{ID: "runs"}, Runs: []Run{{Text: "Open "}, {Text: "editors"}}, Style: caption},
	}}
	if frame := ansi.Strip(Compose(root, 20, 2).Frame); !strings.Contains(frame, "FILES") || !strings.Contains(frame, "OPEN EDITORS") {
		t.Fatalf("cells:\n%s", frame)
	}
	var texts []string
	for _, op := range LayoutScene(root, 200, 40, Metrics{Column: 8, Line: 16, Step: 8}).Ops {
		if op, ok := op.(TextOp); ok {
			texts = append(texts, op.Text)
		}
	}
	if !slices.Equal(texts, []string{"Files", "Open editors"}) {
		t.Fatalf("points: %q", texts)
	}
}
