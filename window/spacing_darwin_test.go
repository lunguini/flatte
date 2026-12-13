package window

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

// The spacing rules (quick-reference.md, "Spacing"), measured from the
// pixels a window draws: every component in its states, at each density,
// in the default theme's light and dark palettes and in Neon. Text is
// located by its line box — where its ink says the line it was set on
// starts — so a rule reads the same for any font: a label's line box is
// calibrated against a plain Label of the same style, whose rect is
// known exactly.

// spacingTol is how far a measured inset may miss its rule, in points.
const spacingTol = 0.5

// spacingScale is the snapshots' pixels per point: a quarter point.
const spacingScale = 4

// probe is the text every measured label shows: a capital, an x-height
// letter and a descender.
const probe = "Hxg"

// look is one theme and appearance the rules are measured in.
type spacingLook struct {
	name   string
	design ds.Theme
	dark   bool
}

func spacingLooks(d ds.Density) []spacingLook {
	def := ds.Default().With(ds.Seeds{Density: d})
	looks := []spacingLook{{"light", def, false}, {"dark", def, true}}
	for _, n := range ds.Builtin() {
		if n.Name == "neon" {
			looks = append(looks, spacingLook{"neon", n.Theme.With(ds.Seeds{Density: d}), true})
		}
	}
	return looks
}

var spacingDensities = []struct {
	name string
	d    ds.Density
}{{"compact", ds.Compact}, {"regular", ds.Regular}, {"comfortable", ds.Comfortable}}

// rig renders nodes in one look and measures them.
type rig struct {
	t      *testing.T
	look   spacingLook
	m      layout.Metrics
	lk     look
	cols   int
	lines  int
	shots  map[string]shot
	bodyLn map[layout.TextStyle]lineCal
}

// shot is a rendered frame and its solved scene.
type shot struct {
	img   image.Image
	scene layout.Scene
	bg    [3]uint8
}

func newRig(t *testing.T, look spacingLook) *rig {
	th := newTheme(fromDesign(&look.design, look.dark))
	return &rig{t: t, look: look, m: th.metrics(), lk: th.lk, cols: 48, lines: 8, shots: map[string]shot{}, bodyLn: map[layout.TextStyle]lineCal{}}
}

// tokens are the look's spacing tokens.
func (r *rig) tokens() ds.Sizes { return r.look.design.Size }
func (r *rig) step() float64    { return r.look.design.Space[1] }

// pitch is a line of text's height in style.
func (r *rig) pitch(style layout.TextStyle) float64 {
	_, h := r.m.MeasureText("M", style, 0)
	return h
}

// room is the vertical room a control's line has, above and below.
func (r *rig) room(style layout.TextStyle) float64 {
	return (r.tokens().Control - r.pitch(style)) / 2
}

// render draws root (a frame of rig's size) once per root's text.
func (r *rig) render(root layout.Node) shot {
	key := fmt.Sprintf("%#v", root)
	if s, ok := r.shots[key]; ok {
		return s
	}
	design := r.look.design
	app := flatte.App[snapState]{State: &snapState{}, View: func(*snapState, flatte.RenderContext) flatte.Frame {
		return flatte.Frame{Root: root, Title: "spacing", Theme: &design}
	}}
	look := flatte.AppearanceLight
	if r.look.dark {
		look = flatte.AppearanceDark
	}
	img, err := Snapshot(app, Options{Width: r.cols, Height: r.lines, Appearance: look}, spacingScale)
	if err != nil {
		r.t.Fatal(err)
	}
	scene := layout.LayoutScene(root, float64(r.cols)*r.m.Column, float64(r.lines)*r.m.Line, r.m)
	c := img.At(img.Bounds().Max.X-1, img.Bounds().Max.Y-1)
	cr, cg, cb, _ := c.RGBA()
	s := shot{img: img, scene: scene, bg: [3]uint8{uint8(cr >> 8), uint8(cg >> 8), uint8(cb >> 8)}}
	r.shots[key] = s
	return s
}

// ink is the bounds, in points, of the pixels in area (points) that
// differ from base's by more than a faint antialiasing step; ok is false
// when none do.
func ink(a, b image.Image, area layout.PointRect) (layout.PointRect, bool) {
	x0, y0 := int(math.Floor(area.X*spacingScale)), int(math.Floor(area.Y*spacingScale))
	x1, y1 := int(math.Ceil((area.X+area.W)*spacingScale)), int(math.Ceil((area.Y+area.H)*spacingScale))
	b0 := a.Bounds()
	x0, y0, x1, y1 = max(x0, b0.Min.X), max(y0, b0.Min.Y), min(x1, b0.Max.X), min(y1, b0.Max.Y)
	minX, minY, maxX, maxY := math.MaxInt, math.MaxInt, -1, -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if inkDiff(a, b, x, y) {
				minX, minY, maxX, maxY = min(minX, x), min(minY, y), max(maxX, x), max(maxY, y)
			}
		}
	}
	if maxX < 0 {
		return layout.PointRect{}, false
	}
	return layout.PointRect{X: float64(minX) / spacingScale, Y: float64(minY) / spacingScale,
		W: float64(maxX+1-minX) / spacingScale, H: float64(maxY+1-minY) / spacingScale}, true
}

// inkOn is the bounds of the pixels in area that differ from the fill
// they are on: per row, the color between area's first and last columns
// (a fill may shade down and, as Neon's accent does, across).
func inkOn(img image.Image, area layout.PointRect) (layout.PointRect, bool) {
	return inkOver(img, area, area)
}

// inkOver is inkOn for part of area, the fill read at area's edges.
func inkOver(img image.Image, area, part layout.PointRect) (layout.PointRect, bool) {
	return ink(img, fillBase{img, int(math.Ceil(area.X * spacingScale)), int(math.Floor((area.X+area.W)*spacingScale)) - 1}, part)
}

// fillBase is img's fill: per row, the colors at columns x0 and x1 and
// between them a blend.
type fillBase struct {
	img    image.Image
	x0, x1 int
}

func (b fillBase) ColorModel() color.Model { return b.img.ColorModel() }
func (b fillBase) Bounds() image.Rectangle { return b.img.Bounds() }
func (b fillBase) At(x, y int) color.Color {
	r0, g0, b0, _ := b.img.At(b.x0, y).RGBA()
	r1, g1, b1, _ := b.img.At(b.x1, y).RGBA()
	t := 0.0
	if b.x1 > b.x0 {
		t = min(max(float64(x-b.x0)/float64(b.x1-b.x0), 0), 1)
	}
	l := func(p, q uint32) uint16 { return uint16(float64(p)*(1-t) + float64(q)*t) }
	return color.RGBA64{l(r0, r1), l(g0, g1), l(b0, b1), 0xffff}
}

// inkDiff reports whether pixel (x, y) differs between a and b by more
// than antialiasing's faintest step.
func inkDiff(a, b image.Image, x, y int) bool {
	ar, ag, ab, _ := a.At(x, y).RGBA()
	br, bg, bb, _ := b.At(x, y).RGBA()
	d := func(p, q uint32) int { return int(p>>8) - int(q>>8) }
	sum := abs(d(ar, br)) + abs(d(ag, bg)) + abs(d(ab, bb))
	return sum > 24
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// lineCal is where a style's ink sits in its line box: from the box's
// left to the ink's, and from its top to the ink's top.
type lineCal struct{ left, top float64 }

// calibrate measures style's ink offsets in a plain Label's line box.
func (r *rig) calibrate(style layout.TextStyle) lineCal {
	if c, ok := r.bodyLn[style]; ok {
		return c
	}
	label := func(text string) layout.Node {
		return layout.Col{NodeBase: layout.NodeBase{PadLeft: 2, PadTop: 1}, Children: []layout.Node{
			layout.Label{NodeBase: layout.NodeBase{ID: "cal"}, Text: text, Style: style},
		}}
	}
	with := r.render(label(probe))
	box := with.scene.Rects["cal"]
	got, ok := inkOn(with.img, box)
	if !ok {
		r.t.Fatalf("%s: no ink for a plain label", r.look.name)
	}
	c := lineCal{left: got.X - box.X, top: got.Y - box.Y}
	r.bodyLn[style] = c
	return c
}

// lineBox is the line box of text set in style whose ink is got.
func (r *rig) lineBox(got layout.PointRect, style layout.TextStyle) layout.PointRect {
	c := r.calibrate(style)
	return layout.PointRect{X: got.X - c.left, Y: got.Y - c.top, W: got.W, H: r.pitch(style)}
}

// spacingCase is one component in one state: its node with text (and
// without, for the ink of its text alone), how it is classed, and the
// rules it checks beyond its class's.
type spacingCase struct {
	name string
	// covers names the components the case measures, for the coverage
	// check: a kit type ("kit.Chip") or a layout control ("layout.Button").
	covers string
	// class picks the rules: boxed text, a boxless toggle, a container.
	class spacingClass
	// node is the component with text (the probe) or none (""), its
	// measured node's ID "c".
	node  func(text string) layout.Node
	style layout.TextStyle
	// side is the side inset its text has from its box (0: ControlInset).
	side func(r *rig) float64
	// leftOnly measures the left side alone (a field's clear button, a
	// menu button's chevron are on the right).
	leftOnly bool
	// short marks a box less than a control tall (a chip, a badge): its
	// line is centered in it, its side a step.
	short bool
	// focused has a caret after the text.
	focused bool
	// rest is a focused toggle unfocused, where its glyph is measured.
	rest func(text string) layout.Node
	// area is a text area: its first line sits the room a single line has
	// from the top.
	area bool
}

type spacingClass int

const (
	classBoxed spacingClass = iota
	classBoxless
	classCentered // an icon in its square: centered both ways
)

// in wraps a component at a known place in the frame, a step in.
func in(n layout.Node) layout.Node {
	return layout.Col{NodeBase: layout.NodeBase{PadLeft: 2, PadTop: 1, NoPadding: true}, Children: []layout.Node{
		layout.Row{NodeBase: layout.NodeBase{NoPadding: true}, Children: []layout.Node{n}},
	}}
}

func boxedCases() []spacingCase {
	body := layout.TextStyle{}
	button := func(name string, b layout.Button) spacingCase {
		return spacingCase{name: name, covers: "layout.Button", style: b.Style, node: func(text string) layout.Node {
			b := b
			b.ID, b.Label = "c", text
			return in(b)
		}}
	}
	field := func(name string, f layout.Input, leftOnly bool) spacingCase {
		return spacingCase{name: name, covers: "layout.Input", style: body, leftOnly: leftOnly, area: f.Multiline, focused: f.Focused, node: func(text string) layout.Node {
			f := f
			f.ID, f.W = "c", layout.Fixed(30)
			if f.Multiline {
				f.H = layout.Fixed(4)
			}
			if f.Placeholder != "" || f.Value == "" && text != "" && f.Placeholder == "" && f.Bare {
				f.Placeholder = text
			} else {
				f.Value = text
				if f.Multiline && text != "" {
					f.Value = text + "\n" + text
				}
				f.Caret = len(f.Value)
			}
			return in(f)
		}}
	}
	cases := []spacingCase{
		button("button/primary", layout.Button{Default: true}),
		button("button/secondary", layout.Button{}),
		button("button/quiet", layout.Button{Plain: true}),
		button("button/danger", layout.Button{Style: layout.TextStyle{Color: layout.ColorDanger}}),
		button("button/focused", layout.Button{Default: true, Focused: true}),
		button("button/disabled", layout.Button{Disabled: true}),
		{name: "select/menu button", covers: "layout.Button", leftOnly: true, node: func(text string) layout.Node {
			return in(layout.Button{NodeBase: layout.NodeBase{ID: "c"}, Label: text, Chevron: layout.IconChevronDown})
		}},
		field("field/filled", layout.Input{}, false),
		field("field/focused", layout.Input{Focused: true}, false),
		field("field/placeholder", layout.Input{Placeholder: "x"}, false),
		field("field/clearable", layout.Input{Clearable: true}, true),
		field("text area/filled", layout.Input{Multiline: true, Wrap: true}, false),
		field("text area/focused", layout.Input{Multiline: true, Wrap: true, Focused: true}, false),
		field("text area/placeholder", layout.Input{Multiline: true, Wrap: true, Placeholder: "x"}, false),
		{name: "segmented/option", covers: "kit.Segmented", style: layout.TextStyle{Color: layout.ColorSecondary},
			side: func(r *rig) float64 { return r.step() }, node: func(text string) layout.Node {
				s := kit.Segmented{ID: "seg", Options: []string{"Aa", text}, Selected: 0}.Layout()
				return in(relabel(s, kit.OptionID("seg", 1), "c"))
			}},
		{name: "chip", covers: "kit.Chip", short: true, style: layout.TextStyle{Role: layout.TextMeta, Color: layout.ColorAccent},
			side: func(r *rig) float64 { return r.step() }, node: func(text string) layout.Node {
				return in(kit.Chip{ID: "c", Text: text}.Layout())
			}},
	}
	return cases
}

// relabel is n with the node whose ID is from given ID to.
func relabel(n layout.Node, from, to string) layout.Node {
	switch v := n.(type) {
	case layout.Fit:
		v.Preferred = relabel(v.Preferred, from, to)
		return v
	case layout.Row:
		kids := slices.Clone(v.Children)
		for i := range kids {
			kids[i] = relabel(kids[i], from, to)
		}
		v.Children = kids
		return v
	case layout.Button:
		if v.ID == from {
			v.ID = to
		}
		return v
	}
	return n
}

// checkBoxed measures a boxed control's text against its box: its line
// box ControlInset (or the case's side) in from the left (and right), and
// the room above it the room below it — for a text area's first line, the
// room a single line has.
func (r *rig) checkBoxed(c spacingCase) []string {
	bad, _ := r.measureBoxed(c)
	return bad
}

// measured is what a check found, for the contact sheet: the box, the
// content measured in it (a line box, a glyph), and the insets.
type measured struct {
	box, content, label layout.PointRect
	note                string
}

func (r *rig) measureBoxed(c spacingCase) ([]string, measured) {
	var ms measured
	with := r.render(c.node(probe))
	box, ok := with.scene.Rects["c"]
	if !ok {
		return []string{"no node c"}, ms
	}
	// Inside the bezel's stroke and corners (and a focus ring), on its fill.
	inner := layout.PointRect{X: box.X + 4, Y: box.Y + 4, W: box.W - 8, H: box.H - 8}
	var got layout.PointRect
	if c.leftOnly || c.focused { // the "H" alone: short of a chevron, a clear button, a caret
		side := r.tokens().ControlInset
		if c.side != nil {
			side = c.side(r)
		}
		part := inner
		part.W = side + r.m.Column - 4
		got, ok = inkOver(with.img, inner, part)
	} else {
		got, ok = inkOn(with.img, inner)
	}
	if !ok {
		return []string{"no text ink"}, ms
	}
	line := r.lineBox(got, c.style)
	ms = measured{box: box, content: line, note: fmt.Sprintf("side %.1f  top %.1f  bottom %.1f", line.X-box.X, line.Y-box.Y, box.Y+box.H-line.Y-line.H)}
	if c.area {
		ms.note = fmt.Sprintf("side %.1f  first line top %.1f", line.X-box.X, line.Y-box.Y)
	}
	side := r.tokens().ControlInset
	if c.side != nil {
		side = c.side(r)
	}
	var bad []string
	if d := line.X - box.X; math.Abs(d-side) > spacingTol {
		bad = append(bad, fmt.Sprintf("text %.2fpt from its left, want %.2f", d, side))
	}
	top := line.Y - box.Y
	switch {
	case c.area:
		if want := r.room(c.style); math.Abs(top-want) > spacingTol {
			bad = append(bad, fmt.Sprintf("first line %.2fpt from its top, want %.2f (a single line's room)", top, want))
		}
		if math.Abs(top/(line.X-box.X)-r.room(c.style)/side) > 0.05 {
			bad = append(bad, fmt.Sprintf("top %.2f vs side %.2f: not a single line's proportion", top, line.X-box.X))
		}
	default:
		bottom := box.Y + box.H - (line.Y + line.H)
		if math.Abs(top-bottom) > spacingTol {
			bad = append(bad, fmt.Sprintf("line %.2fpt from its top, %.2f from its bottom", top, bottom))
		}
		if !c.short {
			if want := r.room(c.style); math.Abs(top-want) > spacingTol {
				bad = append(bad, fmt.Sprintf("line %.2fpt from its top, want %.2f", top, want))
			}
		}
	}
	return bad, ms
}

// toggleCases are the boxless controls in their states.
func toggleCases() []spacingCase {
	var cases []spacingCase
	for _, k := range []struct {
		name string
		kind layout.ToggleKind
	}{{"checkbox", layout.ToggleCheckbox}, {"radio", layout.ToggleRadio}, {"switch", layout.ToggleSwitch}} {
		for _, st := range []struct {
			name string
			t    layout.Toggle
		}{
			{"off", layout.Toggle{}},
			{"on", layout.Toggle{Checked: true}},
			{"focused", layout.Toggle{Checked: true, Focused: true}},
			{"disabled off", layout.Toggle{Disabled: true}},
			{"disabled on", layout.Toggle{Disabled: true, Checked: true}},
		} {
			node := func(t layout.Toggle) func(string) layout.Node {
				return func(text string) layout.Node {
					t.ID, t.Kind, t.Label = "c", k.kind, text
					return in(layout.Col{NodeBase: layout.NodeBase{ID: "col", NoPadding: true}, Children: []layout.Node{
						layout.Label{NodeBase: layout.NodeBase{ID: "cap"}, Text: probe},
						t,
					}})
				}
			}
			c := spacingCase{name: k.name + "/" + st.name, covers: "layout.Toggle", class: classBoxless, node: node(st.t)}
			if st.t.Focused {
				rest := st.t
				rest.Focused = false
				c.rest = node(rest)
			}
			cases = append(cases, c)
		}
	}
	return cases
}

// checkBoxless measures a checkbox, radio or switch: its glyph's ink at
// its container's content edge, where the caption above it starts; its
// label a step after the glyph; its line as tall as the taller of them,
// with no control's room.
func (r *rig) checkBoxless(c spacingCase) []string {
	bad, _ := r.measureBoxless(c)
	return bad
}

func (r *rig) measureBoxless(c spacingCase) ([]string, measured) {
	var ms measured
	with := r.render(c.node(probe))
	col, tg := with.scene.Rects["col"], with.scene.Rects["c"]
	focused := c.rest != nil
	if focused { // measured unfocused (the ring and Neon's glow stand outside the glyph), in its place
		rest := r.render(c.rest(probe))
		if rt := rest.scene.Rects["c"]; rt != tg {
			return []string{fmt.Sprintf("focus moves it: %+v, unfocused %+v", tg, rt)}, ms
		}
		with = rest
	}
	area := layout.PointRect{X: col.X - 6, Y: tg.Y - 2, W: tg.W + 12, H: tg.H + 4}
	parts := inkRuns(with.img, area, 2)
	if len(parts) < 2 {
		return []string{fmt.Sprintf("%d ink runs, want the glyph and its label", len(parts))}, ms
	}
	glyph, label := parts[0], parts[1]
	for _, p := range parts[2:] {
		label = union(label, p)
	}
	var bad []string
	if d := glyph.X - col.X; math.Abs(d) > spacingTol {
		bad = append(bad, fmt.Sprintf("glyph %.2fpt from the content edge its caption starts at, want 0", d))
	}
	line := r.lineBox(label, layout.TextStyle{})
	ms = measured{box: col, content: glyph, label: line,
		note: fmt.Sprintf("glyph at edge %+.1f  gap %.1f  height %.1f", glyph.X-col.X, line.X-glyph.X-glyph.W, tg.H)}
	if gap := line.X - (glyph.X + glyph.W); math.Abs(gap-r.step()) > spacingTol {
		bad = append(bad, fmt.Sprintf("label %.2fpt after the glyph, want a step (%.2f)", gap, r.step()))
	}
	kind := layout.ToggleCheckbox
	if strings.HasPrefix(c.name, "switch") {
		kind = layout.ToggleSwitch
	}
	_, indH := layout.ToggleIndicator(r.m.Sizes, kind)
	if want := max(indH, r.pitch(layout.TextStyle{})); math.Abs(tg.H-want) > spacingTol {
		bad = append(bad, fmt.Sprintf("%.2fpt tall, want its line's %.2f (no control room)", tg.H, want))
	}
	if d := (glyph.Y + glyph.H/2) - (tg.Y + tg.H/2); math.Abs(d) > spacingTol {
		bad = append(bad, fmt.Sprintf("glyph %.2fpt off its line's middle", d))
	}
	return bad, ms
}

// inkRuns splits the ink in area (on its most common color) into runs
// across, parted by gaps of at least gap points, each its ink's bounds.
func inkRuns(img image.Image, area layout.PointRect, gap float64) []layout.PointRect {
	base := fillBase{img, int(math.Ceil(area.X * spacingScale)), int(math.Floor((area.X+area.W)*spacingScale)) - 1}
	x0, y0 := int(math.Ceil(area.X*spacingScale)), int(math.Ceil(area.Y*spacingScale))
	x1, y1 := int(math.Floor((area.X+area.W)*spacingScale)), int(math.Floor((area.Y+area.H)*spacingScale))
	var runs []layout.PointRect
	start, last := -1, -1
	flush := func() {
		if start < 0 {
			return
		}
		part := layout.PointRect{X: float64(start) / spacingScale, Y: area.Y, W: float64(last+1-start) / spacingScale, H: area.H}
		if r, ok := ink(img, base, part); ok {
			runs = append(runs, r)
		}
	}
	for x := x0; x < x1; x++ {
		on := false
		for y := y0; y < y1 && !on; y++ {
			on = inkDiff(img, base, x, y)
		}
		if !on {
			continue
		}
		if start >= 0 && float64(x-last)/spacingScale > gap {
			flush()
			start = -1
		}
		if start < 0 {
			start = x
		}
		last = x
	}
	flush()
	return runs
}

func union(a, b layout.PointRect) layout.PointRect {
	x0, y0 := min(a.X, b.X), min(a.Y, b.Y)
	x1, y1 := max(a.X+a.W, b.X+b.W), max(a.Y+a.H, b.Y+b.H)
	return layout.PointRect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// spacingExempt are components with nothing of their own to space:
// composites of measured parts, or text without a box.
var spacingExempt = map[string]string{
	"kit.Badge":      "a short box as a chip (kit.Chip): the same recipe, not interactive",
	"kit.Divider":    "a hairline",
	"kit.EmptyState": "centered text in a pane",
	"kit.Keys":       "key caps inside text",
	"kit.PaneHeader": "a bar: its row of actions",
	"kit.Tabs":       "a tab strip: its tabs at the row inset",
	"layout.Slider":  "a track that fills its width: no text",
}

// TestSpacingRules measures every boxed and boxless control, in each
// state, density and look, against the spacing rules.
func TestSpacingRules(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	cases := append(boxedCases(), toggleCases()...)
	for _, d := range spacingDensities {
		for _, look := range spacingLooks(d.d) {
			r := newRig(t, look)
			for _, c := range cases {
				var bad []string
				switch c.class {
				case classBoxless:
					bad = r.checkBoxless(c)
				default:
					bad = r.checkBoxed(c)
				}
				for _, b := range bad {
					t.Errorf("%s %s %s: %s", d.name, look.name, c.name, b)
				}
			}
		}
	}
}

// TestSpacingCoverage fails for a kit component or a layout control with
// no row in the spacing rules and no reason it needs none.
func TestSpacingCoverage(t *testing.T) {
	covered := map[string]bool{}
	for _, c := range append(boxedCases(), toggleCases()...) {
		covered[c.covers] = true
	}
	for _, c := range containerCases() {
		covered[c.covers] = true
	}
	var missing []string
	for _, name := range kitComponents(t) {
		if !covered[name] && spacingExempt[name] == "" {
			missing = append(missing, name)
		}
	}
	for _, name := range []string{"layout.Button", "layout.Toggle", "layout.Input", "layout.Slider"} {
		if !covered[name] && spacingExempt[name] == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("components without a spacing row: %v", missing)
	}
}

// kitComponents are the kit's types with a Layout method.
func kitComponents(t *testing.T) []string {
	fset := token.NewFileSet()
	files, err := filepath.Glob(filepath.Join("..", "flatui", "kit", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != "Layout" || len(fn.Recv.List) != 1 {
				continue
			}
			if id, ok := fn.Recv.List[0].Type.(*ast.Ident); ok && id.IsExported() {
				out = append(out, "kit."+id.Name)
			}
		}
	}
	slices.Sort(out)
	return out
}

// containerCase is a container measured from its scene (its padding,
// exact) or its pixels (an icon in its square).
type containerCase struct {
	name, covers string
	check        func(r *rig) []string
}

// fillOf is the rect of the first BoxOp filled with f.
// washOf is the first hairline wash (FillPressed, under 2pt high) in s.
func washOf(s layout.Scene) (layout.PointRect, bool) {
	for _, op := range s.Ops {
		if b, ok := op.(layout.BoxOp); ok && b.Box.Fill == layout.FillPressed && b.Rect.H < 2 {
			return b.Rect, true
		}
	}
	return layout.PointRect{}, false
}

func fillOf(s layout.Scene, f layout.Fill) (layout.PointRect, bool) {
	for _, op := range s.Ops {
		if b, ok := op.(layout.BoxOp); ok && b.Box.Fill == f {
			return b.Rect, true
		}
	}
	return layout.PointRect{}, false
}

// sidesOf are the room between outer and inner on each side.
func roomOf(outer, inner layout.PointRect) (top, right, bottom, left float64) {
	return inner.Y - outer.Y, outer.X + outer.W - (inner.X + inner.W), outer.Y + outer.H - (inner.Y + inner.H), inner.X - outer.X
}

func equalRoom(what string, outer, inner layout.PointRect, want float64) []string {
	t, rt, b, l := roomOf(outer, inner)
	var bad []string
	for _, s := range []struct {
		side string
		v    float64
	}{{"top", t}, {"right", rt}, {"bottom", b}, {"left", l}} {
		if math.Abs(s.v-want) > spacingTol {
			bad = append(bad, fmt.Sprintf("%s: %s room %.2f, want %.2f", what, s.side, s.v, want))
		}
	}
	return bad
}

// centered checks the ink in id's rect (with, against without) is centered
// in it both ways.
func (r *rig) centered(with, without layout.Node) []string {
	a, b := r.render(with), r.render(without)
	box := a.scene.Rects["c"]
	got, ok := ink(a.img, b.img, box)
	if !ok {
		return []string{"no icon ink"}
	}
	t, rt, bt, l := roomOf(box, got)
	var bad []string
	if math.Abs(l-rt) > spacingTol {
		bad = append(bad, fmt.Sprintf("icon %.2f from its left, %.2f from its right", l, rt))
	}
	if math.Abs(t-bt) > spacingTol {
		bad = append(bad, fmt.Sprintf("icon %.2f from its top, %.2f from its bottom", t, bt))
	}
	return bad
}

// rowText checks a row's text line: inset side from the row's left and
// centered down.
func (r *rig) rowText(with, without layout.Node, side float64, style layout.TextStyle) []string {
	a, b := r.render(with), r.render(without)
	row := a.scene.Rects["c"]
	got, ok := ink(a.img, b.img, row)
	if !ok {
		return []string{"no row text"}
	}
	line := r.lineBox(got, style)
	t, _, bt, l := roomOf(row, line)
	var bad []string
	if math.Abs(l-side) > spacingTol {
		bad = append(bad, fmt.Sprintf("text %.2f from the row's fill, want %.2f", l, side))
	}
	if math.Abs(t-bt) > spacingTol {
		bad = append(bad, fmt.Sprintf("text %.2f from the fill's top, %.2f from its bottom", t, bt))
	}
	return bad
}

func containerCases() []containerCase {
	label := func(id, text string) layout.Node {
		return layout.Label{NodeBase: layout.NodeBase{ID: id, W: layout.Grow(1)}, Text: text}
	}
	return []containerCase{
		{"section card", "kit.Section", func(r *rig) []string {
			// A card's rows carry a step across (a Setting's, a ListRow's)
			// and stand a control high: the card pads them a step all round,
			// so their text lands the card inset in.
			row := func(id string) layout.Node {
				return layout.Row{NodeBase: layout.NodeBase{ID: id, W: layout.Grow(1), H: layout.ControlSize(), PadLeft: 1, PadRight: 1}, Align: layout.AlignCenter,
					Children: []layout.Node{label("t"+id, probe)}}
			}
			// Its caption, over the card, stands where its rows' text does.
			var capBad []string
			titled := r.render(in(layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(30), NoPadding: true}, Children: []layout.Node{
				kit.Section{Card: true, Title: probe, Children: []layout.Node{row("a")}}.Layout()}}))
			if card, ok := fillOf(titled.scene, layout.FillTint); !ok {
				capBad = append(capBad, "no titled card")
			} else if got, ok := inkOn(titled.img, layout.PointRect{X: card.X, Y: card.Y - r.tokens().Bar, W: card.W, H: r.tokens().Bar}); !ok {
				capBad = append(capBad, "no caption ink")
			} else if in := r.lineBox(got, layout.TextStyle{Role: layout.TextCaption}).X - card.X; math.Abs(in-r.tokens().CardInset) > spacingTol {
				capBad = append(capBad, fmt.Sprintf("its caption %.2f in from the card, want its rows' text's, the card inset %.2f", in, r.tokens().CardInset))
			}
			sec := kit.Section{Card: true, Children: []layout.Node{row("a"), row("b")}}.Layout()
			s := r.render(in(layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(30), NoPadding: true}, Children: []layout.Node{sec}})).scene
			card, ok := fillOf(s, layout.FillTint)
			if !ok {
				return []string{"no card fill"}
			}
			a, b := s.Rects["a"], s.Rects["b"]
			rows := layout.PointRect{X: a.X, Y: a.Y, W: a.W, H: b.Y + b.H - a.Y}
			bad := equalRoom("card", card, rows, r.step())
			if in := s.Rects["ta"].X - card.X; math.Abs(in-r.tokens().CardInset) > spacingTol {
				bad = append(bad, fmt.Sprintf("a row's text %.2f in from the card, want the card inset %.2f", in, r.tokens().CardInset))
			}
			return append(bad, capBad...)
		}},
		{"card row", "kit.CardRow", func(r *rig) []string {
			row := func(text string) layout.Node {
				return in(layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(30), NoPadding: true}, Children: []layout.Node{
					kit.Section{Card: true, Flush: true, Children: []layout.Node{
						kit.CardRow{ID: "c", Selected: true, Active: true, Children: []layout.Node{layout.Label{Text: text}}}.Layout(),
					}}.Layout(),
				}})
			}
			s := r.render(row(probe)).scene
			card, _ := fillOf(s, layout.FillTint)
			bad := equalRoom("row fill in its card", card, s.Rects["c"], r.tokens().MenuInset)
			// Its text lands on a plain card's: the card inset from the card.
			return append(bad, r.rowText(row(probe), row(""), r.tokens().CardInset-r.tokens().MenuInset, layout.TextStyle{})...)
		}},
		{"list row", "kit.ListRow", func(r *rig) []string {
			row := func(text string) layout.Node {
				return in(layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(30), NoPadding: true}, Children: []layout.Node{
					kit.ListRow{ID: "c", Title: text, Selected: true, Active: true}.Layout()}})
			}
			return r.rowText(row(probe), row(""), r.step(), layout.TextStyle{Role: layout.TextStrong})
		}},
		{"popover list", "kit.Popover", func(r *rig) []string {
			pop := kit.Popover{ID: "pop", Width: layout.Fixed(24), Rows: []kit.ListRow{{ID: "r0", Title: probe}, {ID: "r1", Title: probe}}}.Layout()
			s := r.render(layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1)}, Children: []layout.Node{pop}}).scene
			p, a, b := s.Rects["pop"], s.Rects["r0"], s.Rects["r1"]
			rows := layout.PointRect{X: a.X, Y: a.Y, W: a.W, H: b.Y + b.H - a.Y}
			return equalRoom("popover rows", p, rows, r.tokens().MenuInset)
		}},
		{"section card hairline", "kit.Section", func(r *rig) []string {
			// The wash between two rows starts a step in from the card's
			// side and stops a step short of the other, with a Gutter too.
			var bad []string
			for _, gutter := range []bool{false, true} {
				row := func(id string) layout.Node {
					return layout.Row{NodeBase: layout.NodeBase{ID: id, W: layout.Grow(1), H: layout.ControlSize(), PadLeft: 1, PadRight: 1}, Children: []layout.Node{label("t"+id, probe)}}
				}
				sec := kit.Section{Card: true, Gutter: gutter, Children: []layout.Node{row("a"), row("b")}}.Layout()
				s := r.render(in(layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(30), NoPadding: true}, Children: []layout.Node{sec}})).scene
				card, _ := fillOf(s, layout.FillTint)
				wash, ok := washOf(s)
				if !ok {
					return []string{"no hairline"}
				}
				if l, rt := wash.X-card.X, card.X+card.W-(wash.X+wash.W); math.Abs(l-r.step()) > spacingTol || math.Abs(rt-r.step()) > spacingTol {
					bad = append(bad, fmt.Sprintf("gutter %v: hairline %.2f in from the left, %.2f from the right, want a step %.2f", gutter, l, rt, r.step()))
				}
			}
			return bad
		}},
		{"setting without a control", "kit.Setting", func(r *rig) []string {
			// Its name is centred in its row, as a row's text is, the
			// gutter beside it.
			row := func(text string) layout.Node {
				return in(layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(30), NoPadding: true}, Children: []layout.Node{kit.Setting{ID: "c", Name: text}.Layout()}})
			}
			sh := r.render(row(probe))
			box := sh.scene.Rects["c"]
			got, ok := inkOn(sh.img, box)
			if !ok {
				return []string{"no text ink"}
			}
			line := r.lineBox(got, layout.TextStyle{Role: layout.TextStrong})
			if top, bottom := line.Y-box.Y, box.Y+box.H-(line.Y+line.H); math.Abs(top-bottom) > spacingTol {
				return []string{fmt.Sprintf("name %.2f below its row's top, %.2f above its bottom", top, bottom)}
			}
			return nil
		}},
		{"text area lines", "layout.Input", func(r *rig) []string {
			// A text area H lines high shows H lines, the room a single
			// line has above the first and below the last.
			var bad []string
			inkH := 0.0 // a line's ink, measured in a one-line area
			for _, h := range []int{1, 2, 3, 4} {
				v := strings.TrimSuffix(strings.Repeat(probe+"\n", h), "\n")
				sh := r.render(in(layout.Input{NodeBase: layout.NodeBase{ID: "c", W: layout.Fixed(30), H: layout.Fixed(h)}, Multiline: true, Wrap: true, Value: v}))
				box := sh.scene.Rects["c"]
				inner := layout.PointRect{X: box.X + 4, Y: box.Y + 4, W: box.W - 8, H: box.H - 8}
				all, ok := inkOn(sh.img, inner)
				if !ok {
					return []string{"no text ink"}
				}
				if h == 1 {
					inkH = all.H
				}
				first, pitch := r.lineBox(all, layout.TextStyle{}), r.pitch(layout.TextStyle{})
				// The last line's ink ends a pitch on from the line before's
				// for each line: all h show, none cut short.
				if want := inkH + float64(h-1)*pitch; math.Abs(all.H-want) > spacingTol {
					bad = append(bad, fmt.Sprintf("%d lines high: its lines' ink %.2f high, want %.2f (a line cut short or missing)", h, all.H, want))
				}
				top, bottom := first.Y-box.Y, box.Y+box.H-(first.Y+float64(h)*pitch)
				if want := r.room(layout.TextStyle{}); math.Abs(top-want) > spacingTol || math.Abs(bottom-want) > spacingTol {
					bad = append(bad, fmt.Sprintf("%d lines high: room %.2f above the first line, %.2f below the last, want %.2f", h, top, bottom, want))
				}
			}
			return bad
		}},
		{"tooltip", "window.tooltip", func(r *rig) []string {
			// A tooltip's line stands the menu inset in from its bubble's
			// top and bottom and a step from its sides.
			meta := layout.TextStyle{Role: layout.TextMeta}
			w, h := float64(r.cols)*r.m.Column, float64(r.lines)*r.m.Line
			sf := &surface{h: &host{metrics: r.m}, width: w, height: h}
			scene := sf.withTip(layout.Scene{}, presentation{tip: probe, tipX: 20, tipY: 4})
			th := newTheme(fromDesign(&r.look.design, r.look.dark))
			img := renderScene(scene, th, r.m, w, h, spacingScale, nil, presentation{}, 0, nil)
			var bubble layout.PointRect
			for _, op := range scene.Ops {
				if b, ok := op.(layout.BoxOp); ok && b.Box.Fill == layout.FillRaised {
					bubble = b.Rect
				}
			}
			inner := layout.PointRect{X: bubble.X + 5, Y: bubble.Y + 4, W: bubble.W - 10, H: bubble.H - 8} // inside its stroke and corners
			got, ok := inkOn(img, inner)
			if !ok {
				return []string{"no tooltip text"}
			}
			line := r.lineBox(got, meta)
			top, _, _, left := roomOf(bubble, line)
			bottom := bubble.Y + bubble.H - (line.Y + line.H)
			var bad []string
			if mi := r.tokens().MenuInset; math.Abs(top-mi) > spacingTol || math.Abs(bottom-mi) > spacingTol {
				bad = append(bad, fmt.Sprintf("line %.2f below the top, %.2f above the bottom, want the menu inset %.2f", top, bottom, mi))
			}
			if math.Abs(left-r.step()) > spacingTol {
				bad = append(bad, fmt.Sprintf("line %.2f in from the side, want a step %.2f", left, r.step()))
			}
			return bad
		}},
		{"action", "kit.Action", func(r *rig) []string {
			act := func(icon layout.IconName) layout.Node { return in(kit.Action{ID: "c", Icon: icon}.Layout()) }
			return r.centered(act(layout.IconPlus), act(layout.IconBlank))
		}},
		{"toggle button", "kit.ToggleButton", func(r *rig) []string {
			tb := func(icon layout.IconName) layout.Node {
				return in(kit.ToggleButton{ID: "c", Icon: icon, On: true}.Layout())
			}
			return r.centered(tb(layout.IconPlus), tb(layout.IconBlank))
		}},
	}
}

// TestSpacingContainers measures the containers' padding and the icons
// in their squares, in each density and look.
func TestSpacingContainers(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	for _, d := range spacingDensities {
		for _, look := range spacingLooks(d.d) {
			r := newRig(t, look)
			for _, c := range containerCases() {
				for _, b := range c.check(r) {
					t.Errorf("%s %s %s: %s", d.name, look.name, c.name, b)
				}
			}
		}
	}
}

// TestSpacingContactSheet writes every measured control at Regular
// density, dark and light, with what the rules measured drawn over it:
// its box (magenta), its text's line box or its glyph (cyan), a toggle's
// label (yellow), and the insets in its caption. FLAT_SPACING_SHEET=<dir>
// (it skips otherwise).
func TestSpacingContactSheet(t *testing.T) {
	dir := os.Getenv("FLAT_SPACING_SHEET")
	if dir == "" {
		t.Skip("set FLAT_SPACING_SHEET to a directory to write the sheets")
	}
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	for _, look := range spacingLooks(ds.Regular)[:2] {
		r := newRig(t, look)
		var tiles []*image.RGBA
		for _, c := range append(boxedCases(), toggleCases()...) {
			var ms measured
			if c.class == classBoxless {
				_, ms = r.measureBoxless(c)
			} else {
				_, ms = r.measureBoxed(c)
			}
			caption := layout.Label{Text: c.name + ":  " + ms.note, Style: layout.TextStyle{Role: layout.TextMeta, Color: layout.ColorSecondary}}
			node := c.node(probe)
			if c.rest != nil {
				node = c.rest(probe)
			}
			s := r.render(layout.Col{NodeBase: layout.NodeBase{NoPadding: true}, Children: []layout.Node{node,
				layout.Col{NodeBase: layout.NodeBase{ID: "caption", PadLeft: 2, PadTop: 1, NoPadding: true}, Children: []layout.Node{caption}}}})
			cr := s.scene.Rects["caption"]
			w := max(ms.box.X+ms.box.W, ms.label.X+ms.label.W) + 16
			w = max(w, 330)
			tile := image.NewRGBA(image.Rect(0, 0, int(w*spacingScale), int((cr.Y+cr.H+8)*spacingScale)))
			draw.Draw(tile, tile.Bounds(), s.img, image.Point{}, draw.Src)
			outline(tile, ms.box, color.RGBA{255, 0, 200, 255})
			outline(tile, ms.content, color.RGBA{0, 220, 255, 255})
			if ms.label.W > 0 {
				outline(tile, ms.label, color.RGBA{255, 210, 0, 255})
			}
			tiles = append(tiles, tile)
		}
		const across = 3
		tw, th := 0, 0
		for _, tl := range tiles {
			tw, th = max(tw, tl.Bounds().Dx()), max(th, tl.Bounds().Dy())
		}
		rows := (len(tiles) + across - 1) / across
		sheet := image.NewRGBA(image.Rect(0, 0, tw*across, th*rows))
		draw.Draw(sheet, sheet.Bounds(), image.NewUniform(tiles[0].At(tiles[0].Bounds().Max.X-1, tiles[0].Bounds().Max.Y-1)), image.Point{}, draw.Src)
		for i, tl := range tiles {
			at := image.Pt((i%across)*tw, (i/across)*th)
			draw.Draw(sheet, tl.Bounds().Add(at), tl, image.Point{}, draw.Src)
		}
		f, err := os.Create(filepath.Join(dir, "spacing-"+look.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, sheet); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}

// outline strokes r (points) one pixel wide in c.
func outline(img *image.RGBA, r layout.PointRect, c color.Color) {
	x0, y0 := int(math.Round(r.X*spacingScale)), int(math.Round(r.Y*spacingScale))
	x1, y1 := int(math.Round((r.X+r.W)*spacingScale))-1, int(math.Round((r.Y+r.H)*spacingScale))-1
	for x := x0; x <= x1; x++ {
		img.Set(x, y0, c)
		img.Set(x, y1, c)
	}
	for y := y0; y <= y1; y++ {
		img.Set(x0, y, c)
		img.Set(x1, y, c)
	}
}
