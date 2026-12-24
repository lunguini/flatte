package kit

import (
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/theme"
)

var points = layout.Metrics{Column: 8, Line: 16, Step: 8, Border: 1, DefaultPadding: true}

func sample() layout.Node {
	return layout.Col{Children: []layout.Node{
		PaneHeader{ID: "head", Title: "Files", Meta: "3", Actions: []layout.Node{layout.Button{NodeBase: layout.NodeBase{ID: "add"}, Icon: layout.IconPlus, Label: "+"}}}.Layout(),
		Tabs{ID: "tabs", Tabs: []Tab{{ID: "t0", Label: "main.go"}, {ID: "t1", Label: "go.mod", Modified: true}}, Active: 0}.Layout(),
		ListRow{ID: "r0", Icon: layout.IconFile, Title: "main.go", Meta: "M", Selected: true, Active: true}.Layout(),
		ListRow{ID: "r1", Title: "util.go", Selected: true}.Layout(),
		ListRow{ID: "r2", Title: "deep.go", Indent: 2}.Layout(),
		Segmented{ID: "seg", Options: []string{"Off", "On"}, Selected: 1}.Layout(),
		Badge{Text: "2", Tone: ToneWarning}.Layout(),
		Section{ID: "sec", Title: "General", Children: []layout.Node{
			Setting{ID: "set", Name: "Wrap", Description: "Soft-wrap long lines.", Control: layout.Toggle{NodeBase: layout.NodeBase{ID: "wrap"}, Kind: layout.ToggleSwitch}}.Layout(),
		}}.Layout(),
	}}
}

// In a window the components take the token heights; density restyles
// them through Metrics.Sizes.
func TestComponentHeightsInPoints(t *testing.T) {
	s := layout.LayoutScene(sample(), 600, 800, points)
	for id, want := range map[string]float64{"head": 42, "tabs": 36, "t0": 36, "r0": 26, "r1": 26, "seg": 34} {
		if h := s.Rects[id].H; h != want {
			t.Errorf("%s height %v, want %v", id, h, want)
		}
	}
	compact := theme.Default().With(theme.Seeds{Density: theme.Compact})
	m := points
	m.Sizes = compact.Size
	s = layout.LayoutScene(sample(), 600, 800, m)
	if h := s.Rects["tabs"].H; h != 32 {
		t.Errorf("compact tabs %v", h)
	}
	if h := s.Rects["r0"].H; h != compact.Size.Row {
		t.Errorf("compact row %v", h)
	}
	// An icon is the density's icon size wide: 16pt regular, 14 compact.
	icon := layout.Row{Children: []layout.Node{layout.Row{NodeBase: layout.NodeBase{ID: "i", NoPadding: true}, Children: []layout.Node{Icon(layout.IconFile, layout.ColorPrimary)}}}}
	for _, c := range []struct {
		m    layout.Metrics
		want float64
	}{{points, 16}, {m, compact.Size.Icon}} {
		if w := layout.LayoutScene(icon, 200, 100, c.m).Rects["i"].W; w != c.want {
			t.Errorf("icon %v wide, want %v", w, c.want)
		}
	}
	if w := layout.Compose(icon, 20, 2).Rects["i"].W; w != 2 {
		t.Errorf("terminal icon %d columns, want 2", w)
	}
	// Indent shifts a row's content by steps.
	if d := s.Rects["r2"]; d.W == 0 {
		t.Fatal("indented row missing")
	}
}

// In a terminal every bar and row is one line, and the IDs are where the
// clicks land.
func TestComponentsInCells(t *testing.T) {
	c := layout.Compose(sample(), 60, 30)
	for _, id := range []string{"head", "tabs", "t0", "t1", "r0", "r1", "r2", "seg", OptionID("seg", 0), OptionID("seg", 1), "set", "wrap", "add"} {
		r, ok := c.Rects[id]
		if !ok {
			t.Errorf("%s not laid out", id)
			continue
		}
		if (id == "head" || id == "tabs" || strings.HasPrefix(id, "r")) && r.H != 1 {
			t.Errorf("%s is %d lines", id, r.H)
		}
	}
	if got := c.Rects[OptionID("seg", 1)].X; got <= c.Rects[OptionID("seg", 0)].X {
		t.Error("segments not side by side")
	}
	if c.Rects["r2"].W != c.Rects["r0"].W {
		t.Error("rows differ in width")
	}
}

// Selection: the active list's row is Selected (the strong fill, and a
// highlight in an unthemed terminal), an inactive one takes the quiet fill.
// A row's title can be rich: Runs take Title's place (a quick open's match
// highlights) with the row's selection, and a run without a color of its
// own takes the title's.
func TestListRowRuns(t *testing.T) {
	row := ListRow{ID: "q", Icon: layout.IconFile, TitleColor: layout.ColorSecondary,
		Runs: []layout.Run{{Text: "ma", Style: layout.TextStyle{Color: layout.ColorAccent, Bold: true}}, {Text: "in.go"}}}
	s := layout.LayoutScene(row.Layout(), 300, 100, points)
	var text string
	found := false
	for _, op := range s.Ops {
		if op, ok := op.(layout.TextOp); ok && len(op.Runs) > 0 {
			found = true
			for _, r := range op.Runs {
				text += r.Text
			}
			if op.Runs[0].Style.Color != layout.ColorAccent || !op.Runs[0].Style.Bold {
				t.Errorf("first run %+v", op.Runs[0].Style)
			}
			if op.Style.Color != layout.ColorSecondary || op.Runs[1].Style.Color != layout.ColorSecondary {
				t.Errorf("the title's style %v is the row's; a plain run's %v takes it", op.Style.Color, op.Runs[1].Style.Color)
			}
		}
	}
	if !found || text != "main.go" {
		t.Errorf("runs drawn: %q", text)
	}
	if b := (ListRow{Runs: []layout.Run{{Text: "x"}}, Selected: true, Active: true}).Layout().(layout.Row).Box; !b.Selected {
		t.Error("a rich row lost its selection")
	}
	c := layout.Compose(row.Layout(), 30, 1)
	if !strings.Contains(stripANSI(c.Frame), "main.go") {
		t.Errorf("cells: %q", c.Frame)
	}
}

// Icon is a component's icon on its own: 16 points in a window (the size
// of a row's and a tab's), its glyph in a terminal.
func TestIcon(t *testing.T) {
	n := layout.Row{Children: []layout.Node{Icon(layout.IconFolder, layout.ColorSecondary)}}
	s := layout.LayoutScene(n, 100, 100, points)
	var icons []layout.IconOp
	for _, op := range s.Ops {
		if i, ok := op.(layout.IconOp); ok {
			icons = append(icons, i)
		}
	}
	if len(icons) != 1 || icons[0].Rect.W != 16 || icons[0].Name != layout.IconFolder {
		t.Errorf("icons %+v", icons)
	}
	c := layout.Compose(Icon(layout.IconFolder, layout.ColorSecondary), 10, 1)
	if !strings.HasPrefix(stripANSI(c.Frame), "▸") {
		t.Errorf("cells: %q", c.Frame)
	}
}

func TestActionTextGlyphUsesWindowTextWidthAndTwoTerminalCells(t *testing.T) {
	m := points
	m.MeasureText = func(text string, _ layout.TextStyle, _ float64) (float64, float64) {
		return float64(len([]rune(text))) * 10, 16
	}
	root := func(glyph string) layout.Node {
		return layout.Row{Align: layout.AlignStart, Children: []layout.Node{
			Action{ID: "shortcut", Icon: layout.IconNone, Glyph: glyph}.Layout(),
		}}
	}
	two := layout.LayoutScene(root("M↓"), 100, 32, m).Rects["shortcut"]
	one := layout.LayoutScene(root("M"), 100, 32, m).Rects["shortcut"]
	if two.W != 26 || one.W != 16 {
		t.Fatalf("window widths: two glyphs %v, one glyph %v; want 26 and 16", two.W, one.W)
	}

	var text string
	for _, op := range layout.LayoutScene(root("M↓"), 100, 32, m).Ops {
		if label, ok := op.(layout.TextOp); ok {
			text = label.Text
		}
	}
	if text != "M↓" {
		t.Fatalf("window text %q, want both glyphs", text)
	}
	terminal := layout.Compose(Action{Icon: layout.IconNone, Glyph: "M↓"}.Layout(), 2, 1)
	got := strings.TrimRight(stripANSI(terminal.Frame), " ")
	want, err := os.ReadFile("testdata/action-text.golden")
	if err != nil {
		t.Fatal(err)
	}
	if got != strings.TrimRight(string(want), "\n") {
		t.Fatalf("terminal text %q, want %q", got, want)
	}
}

func TestActionTextGlyphTakesItsFullTerminalWidth(t *testing.T) {
	for glyph, want := range map[string]string{"Replace": "Replace|", "表": "表|", "M": "M |"} {
		root := layout.Row{Align: layout.AlignStart, Children: []layout.Node{
			Action{Icon: layout.IconNone, Glyph: glyph}.Layout(), layout.Label{Text: "|"},
		}}
		got := strings.TrimRight(stripANSI(layout.Compose(root, 12, 1).Frame), " \n")
		if got != want {
			t.Errorf("glyph %q renders %q, want %q", glyph, got, want)
		}
	}
}

// A card's rows sit a step in from its sides, as far as from its top and
// bottom (one step above the first and below the last), so the text is
// never closer to the card's edge than to the row above it.
func TestSectionCardInsets(t *testing.T) {
	sec := Section{ID: "sec", Title: "Editor", Card: true, Children: []layout.Node{
		Setting{ID: "set", Name: "Wrap", Control: layout.Toggle{NodeBase: layout.NodeBase{ID: "wrap"}}}.Layout(),
		Setting{ID: "set2", Name: "Indent", Control: layout.Toggle{NodeBase: layout.NodeBase{ID: "indent"}}}.Layout(),
	}}.Layout()
	s := layout.LayoutScene(sec, 300, 300, points)
	card, row, next := s.Rects["sec"], s.Rects["set"], s.Rects["set2"]
	if row.X != card.X+points.Step {
		t.Errorf("the row starts %v from the card's side, a step %v", row.X-card.X, points.Step)
	}
	// A step above and below each row, and the hairline between two.
	if between := next.Y - row.Y - row.H; between != 2*points.Step+1 {
		t.Errorf("rows are %v apart, a step, the hairline and a step %v", between, 2*points.Step+1)
	}
}

// The chosen option is the selection: the accent, inset in the lifted
// track so a rim of track frames it, under on-accent text; the
// others sit on the track and take hover. The control's focus lands on the
// chosen option alone.
func TestSegmentedChosenIsAccent(t *testing.T) {
	seg := Segmented{ID: "seg", Options: []string{"Tabs", "2 spaces", "4 spaces"}, Selected: 1, Focused: true}
	track := seg.Layout().(layout.Fit).Preferred.(layout.Row)
	if track.Box.Fill != layout.FillLift {
		t.Errorf("track fill %v, want the lifted control surface", track.Box.Fill)
	}
	for i, o := range track.Children {
		b, ok := o.(layout.Button)
		if !ok {
			t.Fatalf("option %d is %T, want a Button", i, o)
		}
		chosen := i == 1
		if b.Style.Role != layout.TextBody || b.Style.Bold {
			t.Errorf("option %d changes weight", i)
		}
		if b.Focused != chosen || b.Box.Selected {
			t.Errorf("option %d: focused %v selected %v", i, b.Focused, b.Box.Selected)
		}
		if fill := b.Box.Fill == layout.FillAccent; fill != chosen || b.Box.Interactive == chosen {
			t.Errorf("option %d: fill %v interactive %v", i, b.Box.Fill, b.Box.Interactive)
		}
		if on := b.Style.Color == layout.ColorOnAccent; on != chosen {
			t.Errorf("option %d: text color %v", i, b.Style.Color)
		}
	}
	// Laid out, the accent sits SegmentInset inside the track on every side
	// it shares with it, and clicking it still hits the option's full rect.
	sc := layout.LayoutScene(seg.Layout(), 400, 60, points)
	tr, opt := sc.Rects["seg"], sc.Rects[OptionID("seg", 1)]
	var accent *layout.PointRect
	for _, op := range sc.Ops {
		if b, ok := op.(layout.BoxOp); ok && b.Box.Fill == layout.FillAccent {
			r := b.Rect
			accent = &r
		}
	}
	if accent == nil {
		t.Fatal("no accent box for the chosen option")
	}
	if accent.Y != tr.Y+SegmentInset || accent.Y+accent.H != tr.Y+tr.H-SegmentInset || accent.X != opt.X+SegmentInset || accent.W != opt.W-2*SegmentInset {
		t.Errorf("accent %+v in option %+v, track %+v: want %v points inside", *accent, opt, tr, SegmentInset)
	}
	if hit, _ := sc.HitTest(opt.X+1, opt.Y+1); hit != OptionID("seg", 1) {
		t.Errorf("the rim of the chosen option hits %q", hit)
	}
}

func TestListRowSelection(t *testing.T) {
	box := func(n layout.Node) layout.Box { return n.(layout.Row).Box }
	if b := box(ListRow{Selected: true, Active: true}.Layout()); !b.Selected || b.Fill != layout.FillNone {
		t.Errorf("active selection %+v", b)
	}
	if b := box(ListRow{Selected: true}.Layout()); b.Selected || b.Fill != layout.FillSelectionInactive {
		t.Errorf("inactive selection %+v", b)
	}
	if b := box(ListRow{}.Layout()); b.Selected || b.Fill != layout.FillNone || !b.Interactive {
		t.Errorf("plain row %+v", b)
	}
	if b := box(ListRow{Disabled: true}.Layout()); b.Interactive {
		t.Error("disabled row hovers")
	}
}

func TestTonesHaveTints(t *testing.T) {
	dark := theme.Default().Dark
	seen := map[layout.Fill]bool{}
	for tone := ToneNeutral; tone <= ToneDanger; tone++ {
		f := tone.fill()
		if f == layout.FillNone || seen[f] {
			t.Errorf("tone %d fill %d", tone, f)
		}
		seen[f] = true
		if _, ok := layout.FillColor(&dark, f); !ok {
			t.Errorf("tone %d fill has no color", tone)
		}
	}
}

// The active tab carries the accent edge on top; the others hover.
func TestActiveTabEdge(t *testing.T) {
	row := Tabs{Tabs: []Tab{{ID: "a", Label: "one"}, {ID: "b", Label: "two"}}, Active: 1}.Layout().(layout.Row)
	a, b := row.Children[0].(layout.Row).Box, row.Children[2].(layout.Row).Box // the gap between
	if a.Edge != layout.SideNone || !a.Interactive {
		t.Errorf("inactive tab %+v", a)
	}
	if b.Edge != layout.SideTop || b.Fill != layout.FillContent {
		t.Errorf("active tab %+v", b)
	}
	// Tabs and the strip stand on the panel below: top corners round.
	for _, box := range []layout.Box{a, b, row.Box} {
		if !box.Round || box.Flat != layout.SideBottom {
			t.Errorf("not rounded on top only: %+v", box)
		}
	}
	s := layout.LayoutScene(row, 400, 40, points)
	for _, op := range s.Ops {
		if bo, ok := op.(layout.BoxOp); ok && bo.ID == "b" && bo.Box.Edge == layout.SideTop {
			return
		}
	}
	t.Error("the active tab's edge is not in the scene")
}

// A segmented option's label sits in the middle of the control's height,
// not at its top.
// An option is a button the height of the track (its label centered is the
// host's button drawing, as any Button's).
func TestSegmentedLabelsCentered(t *testing.T) {
	s := layout.LayoutScene(Segmented{ID: "seg", Options: []string{"Off", "On"}}.Layout(), 300, 100, points)
	track := s.Rects["seg"]
	found := 0
	for _, op := range s.Ops {
		if c, ok := op.(layout.ControlOp); ok && c.Kind == layout.ControlButton {
			found++
			if c.Rect.H != track.H {
				t.Errorf("option %q is %v tall in a %v track", c.Label, c.Rect.H, track.H)
			}
		}
	}
	if found != 2 {
		t.Fatalf("%d options drawn", found)
	}
}

// A tab's close action sits inside the tab, after its label, on the tab's
// line; a modified tab shows the dot in its place under the same ID.
func TestTabCloseAction(t *testing.T) {
	strip := Tabs{Tabs: []Tab{{ID: "a", Label: "main.go", Close: "a:x"}, {ID: "b", Label: "go.mod", Close: "b:x", Modified: true}}}
	for _, rects := range []map[string]layout.PointRect{
		layout.LayoutScene(strip.Layout(), 600, 36, points).Rects,
		cellRects(layout.Compose(strip.Layout(), 60, 1).Rects),
	} {
		for _, id := range []string{"a", "b"} {
			tab, x := rects[id], rects[id+":x"]
			if x.W == 0 || x.X < tab.X || x.X+x.W > tab.X+tab.W || x.Y < tab.Y || x.Y+x.H > tab.Y+tab.H {
				t.Errorf("%s: action %+v not inside tab %+v", id, x, tab)
			}
		}
	}
	row := strip.Layout().(layout.Row)
	icons := func(n layout.Node) (names []layout.IconName) {
		for _, k := range n.(layout.Row).Children {
			if a, ok := k.(layout.Row); ok {
				for _, c := range a.Children {
					if i, ok := c.(layout.Icon); ok {
						names = append(names, i.Name)
					}
				}
			}
		}
		return names
	}
	if got := icons(row.Children[0]); len(got) != 1 || got[0] != layout.IconClose {
		t.Errorf("closable tab icons %v", got)
	}
	if got := icons(row.Children[2]); len(got) != 1 || got[0] != layout.IconDot {
		t.Errorf("modified tab icons %v", got)
	}
}

// Fill shares the strip: equal tab widths, no spacer.
func TestTabsFill(t *testing.T) {
	s := layout.LayoutScene(Tabs{Fill: true, Tabs: []Tab{{ID: "a", Label: "a"}, {ID: "b", Label: "a much longer name"}}}.Layout(), 400, 36, points)
	if a, b := s.Rects["a"], s.Rects["b"]; a.W != b.W || a.W+b.W != 400-TabGap {
		t.Errorf("filled tabs %v and %v", a.W, b.W)
	}
}

func TestTabsAutoFillMeasuresNaturalContentInBothHosts(t *testing.T) {
	makeTabs := func(rest bool) Tabs {
		t := Tabs{
			ID: "tabs", AutoFill: true, Active: 0,
			Tabs: []Tab{{ID: "a", Label: "alpha.go", Close: "a:x"}, {ID: "b", Label: "beta.go", Close: "b:x"}},
		}
		if rest {
			t.Rest = layout.Label{NodeBase: layout.NodeBase{ID: "folder"}, Text: "src › internal", Truncate: true}
		}
		return t
	}

	// The labels and close actions fit without the folder. The intrinsic Rest
	// width participates in the auto-fill choice, although its visible wrapper
	// expands into the remaining room when the natural branch is selected.
	withoutRest := layout.Compose(makeTabs(false).Layout(), 32, 1)
	withRest := layout.Compose(makeTabs(true).Layout(), 32, 1)
	if _, filled := withoutRest.Rects["tabs.fill"]; filled {
		t.Fatalf("tabs filled without Rest: %q", withoutRest.Frame)
	}
	if _, filled := withRest.Rects["tabs.fill"]; !filled {
		t.Fatalf("tabs did not account for Rest: %q", withRest.Frame)
	}

	m := points
	m.MeasureText = func(text string, _ layout.TextStyle, _ float64) (float64, float64) {
		if strings.Contains(text, "alpha") || strings.Contains(text, "beta") {
			return float64(len([]rune(text))) * 17, 16
		}
		return float64(len([]rune(text))) * 8, 16
	}
	wide := layout.LayoutScene(makeTabs(true).Layout(), 500, 36, m)
	if _, filled := wide.Rects["tabs.fill"]; filled {
		t.Fatal("wide point strip unexpectedly filled")
	}
	narrow := layout.LayoutScene(makeTabs(true).Layout(), 180, 36, m)
	if _, filled := narrow.Rects["tabs.fill"]; !filled {
		t.Fatal("point text metrics did not select the filled branch")
	}
	if a, b := narrow.Rects["a"], narrow.Rects["b"]; a.W != b.W {
		t.Fatalf("auto-filled point tabs are not equal width: %v and %v", a.W, b.W)
	}

	minimum := makeTabs(false)
	minimum.Rest = layout.Fit{
		Preferred: layout.Label{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Text: "folder", Truncate: true},
		Fallback:  &layout.Spacer{},
		MinWidth:  layout.Fixed(12),
	}
	if _, filled := layout.Compose(minimum.Layout(), 32, 1).Rects["tabs.fill"]; !filled {
		t.Fatal("a growing Rest's minimum width did not participate in the fill choice")
	}
}

func TestTabsAutoFillTerminalGolden(t *testing.T) {
	strip := Tabs{ID: "tabs", AutoFill: true, Active: 1, Tabs: []Tab{
		{ID: "a", Label: "main.go", Close: "a:x"},
		{ID: "b", Label: "long_name.go", Close: "b:x"},
	}}
	c := layout.Compose(strip.Layout(), 24, 1)
	if _, filled := c.Rects["tabs.fill"]; !filled {
		t.Fatal("fixture did not select auto-fill")
	}
	got := strings.TrimRight(stripANSI(c.Frame), " ")
	want, err := os.ReadFile("testdata/tabs-auto-fill.golden")
	if err != nil {
		t.Fatalf("%v; actual terminal frame: %q", err, got)
	}
	if got != strings.TrimRight(string(want), "\n") {
		t.Fatalf("terminal tabs %q, want %q", got, want)
	}
}

func TestTabsAutoFillDefersToHeldWidths(t *testing.T) {
	strip := Tabs{ID: "tabs", AutoFill: true, Scroll: true, Held: 30, Tabs: []Tab{
		{ID: "a", Label: "first", W: layout.Fixed(16)},
		{ID: "b", Label: "second", W: layout.Fixed(13)},
	}}
	node, ok := strip.Layout().(layout.Row)
	if !ok {
		t.Fatalf("held AutoFill layout is %T, want a stable row", strip.Layout())
	}
	if !node.Box.ReportLeave {
		t.Fatal("held strip does not report pointer leave")
	}
	if _, filled := layout.Compose(node, 24, 1).Rects["tabs.fill"]; filled {
		t.Fatal("AutoFill replaced explicitly held tab widths")
	}
}

// Tabs stand apart by their own shape: a plain gap of the strip between
// them, no hairline.
func TestTabsStandApart(t *testing.T) {
	strip := Tabs{Tabs: []Tab{{ID: "a", Label: "a.go"}, {ID: "b", Label: "b.go"}, {ID: "c", Label: "c.go"}}, Active: 0}
	s := layout.LayoutScene(strip.Layout(), 600, 36, points).Rects
	if d := s["b"].X - s["a"].X - s["a"].W; d != TabGap {
		t.Errorf("%v points between tabs", d)
	}
	c := layout.Compose(strip.Layout(), 60, 1).Rects
	if d := c["c"].X - c["b"].X - c["b"].W; d != 1 {
		t.Errorf("%v columns between tabs", d)
	}
	if b := strip.Layout().(layout.Row).Children[1].(layout.Col).Box; b != (layout.Box{}) {
		t.Errorf("between tabs: %+v", b)
	}
	strip.Surface = layout.FillField
	if b := strip.Layout().(layout.Row).Children[0].(layout.Row).Box; b.Fill != layout.FillField {
		t.Errorf("the active tab on a field: %+v", b)
	}
}

// A scrolling strip never squeezes its tabs: they keep their names' width
// (or, sharing the room, MinTabCols) and the rest is scrolled to.
func TestTabsScroll(t *testing.T) {
	var tabs []Tab
	for i := range 10 {
		tabs = append(tabs, Tab{ID: string(rune('a' + i)), Label: "some_file_name.go", Close: string(rune('a'+i)) + "x"})
	}
	plus := Action{ID: "new", Icon: layout.IconPlus}.Layout()
	one := layout.LayoutScene(Tabs{ID: "s", Scroll: true, Tabs: tabs[:1], Trailing: []layout.Node{plus}}.Layout(), 400, 36, points).Rects
	if n, a := one["new"], one["a"]; n.W == 0 || n.X != a.X+a.W {
		t.Errorf("+ at %v, the tab at %v: want it right after", n, a)
	}
	for _, fill := range []bool{false, true} {
		strip := Tabs{ID: "s", Scroll: true, Fill: fill, Tabs: tabs, Trailing: []layout.Node{plus}}
		r := layout.LayoutScene(strip.Layout(), 400, 36, points).Rects
		view, content := r[strip.ViewID()], r[strip.ContentID()]
		if view.W > 400 || content.W <= view.W {
			t.Fatalf("fill %v: view %v content %v", fill, view, content)
		}
		want := float64(MinTabCols) * points.Column
		if !fill {
			want = one["a"].W
		}
		if d := r["j"].W - want; !fill && d != 0 || d < -TabGap || d > 0 {
			t.Errorf("fill %v: the last tab is %v wide, want %v", fill, r["j"].W, want)
		}
		if fill && (r["new"].X+r["new"].W > 400 || r["new"].W == 0) {
			t.Errorf("crowded, + is out of sight: %v", r["new"])
		}
		strip.Offset = 1000
		r = layout.LayoutScene(strip.Layout(), 400, 36, points).Rects
		if j := r["j"]; j.X+j.W > view.X+view.W+.01 {
			t.Errorf("fill %v: scrolled to the end, the last tab ends at %v of %v", fill, j.X+j.W, view.X+view.W)
		}
		scene := layout.LayoutScene(strip.Layout(), 400, 36, points)
		if id, _ := scene.HitTest(view.X+1, 10); id == "a" || id == "" {
			t.Errorf("fill %v: the first point hits %q", fill, id)
		}
	}
	// In a terminal the window clips whole cells.
	strip := Tabs{ID: "s", Scroll: true, Tabs: tabs, Offset: 3}
	c := layout.Compose(strip.Layout(), 40, 1)
	if r := c.Rects["a"]; r.X != -3 {
		t.Errorf("scrolled by 3: the first tab at %d", r.X)
	}
}

// Closing a tab by its close action leaves the next tab's right there.
func TestHoldTabs(t *testing.T) {
	widths := []float64{100, 150, 120}
	for _, tc := range []struct {
		i    int
		fill bool
		want []float64
	}{
		{0, false, []float64{100, 120}}, {1, false, []float64{100, 150}}, {2, false, []float64{100, 271}},
		{2, true, []float64{371.0 / 2, 371.0 / 2}}, {3, false, nil}, {-1, false, nil},
	} {
		if got := HoldTabs(widths, tc.i, 1, 300, tc.fill); !slices.Equal(got, tc.want) {
			t.Errorf("%d fill %v: %v, want %v", tc.i, tc.fill, got, tc.want)
		}
	}
	if got := HoldTabs([]float64{100, 250}, 1, 1, 300, false); got[0] != 300 {
		t.Errorf("past the limit: %v", got)
	}
	if got := HoldTabs([]float64{100}, 0, 1, 300, false); len(got) != 0 {
		t.Errorf("the only tab: %v", got)
	}
	if !slices.Equal(widths, []float64{100, 150, 120}) {
		t.Errorf("the caller's widths changed: %v", widths)
	}
	// Laid out so, the close actions coincide, scrolled to the end too.
	strip := Tabs{ID: "s", Scroll: true, Offset: 1000}
	for i := range 8 {
		id := string(rune('a' + i))
		strip.Tabs = append(strip.Tabs, Tab{ID: id, Label: strings.Repeat(id, 4+3*i), Close: id + "x"})
	}
	before := layout.LayoutScene(strip.Layout(), 400, 36, points).Rects
	var ws []float64
	for _, tab := range strip.Tabs {
		ws = append(ws, before[tab.ID].W)
	}
	content := before[strip.ContentID()]
	after := strip
	after.Tabs = slices.Delete(slices.Clone(strip.Tabs), 5, 6)
	for j, w := range HoldTabs(ws, 5, TabGap, 300, false) {
		after.Tabs[j].W = layout.Points(int(math.Round(w)))
	}
	after.Held = int(math.Ceil(content.W / points.Column))
	after.Offset = int((before[strip.ViewID()].X - content.X) / points.Column)
	s := layout.LayoutScene(after.Layout(), 400, 36, points)
	if a, b := before["fx"], s.Rects["gx"]; math.Abs(a.X-b.X) > points.Column {
		t.Errorf("closed at %v, the next close action is at %v", a.X, b.X)
	}
	if b := after.Layout().(layout.Row).Box; !b.ReportLeave {
		t.Error("a held strip does not report the pointer leaving")
	}
}

// A divider's title is between two equal lines, away from the rows around.
func TestDivider(t *testing.T) {
	col := layout.Col{Children: []layout.Node{
		ListRow{ID: "above", Title: "a"}.Layout(), Divider{ID: "d", Title: "Remote"}.Layout(), ListRow{ID: "below", Title: "b"}.Layout(), layout.NewSpacer(),
	}}
	s := layout.LayoutScene(col, 300, 200, points)
	var lines []layout.BoxOp
	var title layout.TextOp
	for _, op := range s.Ops {
		switch o := op.(type) {
		case layout.BoxOp:
			if o.Box.Fill == layout.FillPressed {
				lines = append(lines, o)
			}
		case layout.TextOp:
			if strings.EqualFold(o.Text, "Remote") {
				title = o
			}
		}
	}
	d := s.Rects["d"]
	if len(lines) != 1 || lines[0].Rect.H != 1 || lines[0].Rect.W <= 0 {
		t.Fatalf("lines %+v", lines)
	}
	if mid := lines[0].Rect.Y; math.Abs(mid-(d.Y+d.H/2)) > 1 || title.Rect.X >= lines[0].Rect.X || title.Rect.X-d.X > 10 || lines[0].Rect.X+lines[0].Rect.W < d.X+d.W-10 {
		t.Errorf("line at %v in %+v, title %+v", mid, d, title.Rect)
	}
	if above := title.Rect.Y - d.Y; above < 4 {
		t.Errorf("%v above the title", above)
	}
	if first := layout.LayoutScene(Divider{ID: "d", Title: "x", First: true}.Layout(), 300, 200, points).Rects["d"]; first.H > 200 {
		t.Errorf("first %+v", first)
	}
	frame := layout.Compose(Divider{Title: "Remote"}.Layout(), 20, 1).Frame
	if !strings.Contains(frame, "───") || !strings.Contains(strings.ToLower(frame), "remote") {
		t.Errorf("terminal: %q", frame)
	}
	if plain := layout.Compose(Divider{}.Layout(), 10, 1).Frame; strings.Count(plain, "─") != 8 {
		t.Errorf("untitled: %q", plain)
	}
}

func TestNameEnd(t *testing.T) {
	for name, want := range map[string]int{"a.go": 3, ".gitignore": 0, "README": 0, "x.": 0, "a.tar.gz": 3, "v1.2 notes here": 0, "a.verylongextension": 0,
		"invoice_test.go": 8, "Table.spec.ts": 8, "env.d.ts": 5, "_test.go": 3} {
		if got := NameEnd(name); got != want {
			t.Errorf("%s: %d, want %d", name, got, want)
		}
	}
}

// End nodes sit at the strip's far end.
func TestTabsEnd(t *testing.T) {
	end := []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "where"}, Text: "internal"}}
	for _, scroll := range []bool{false, true} {
		r := layout.LayoutScene(Tabs{ID: "s", Scroll: scroll, Tabs: []Tab{{ID: "a", Label: "a"}}, End: end}.Layout(), 400, 36, points).Rects["where"]
		if r.X+r.W != 400-points.Step {
			t.Errorf("scroll %v: ends at %v", scroll, r.X+r.W)
		}
	}
}

// Rest takes what the tabs leave of the strip, in the frame they are
// drawn in: a Fit there drops it when that is too little, and it is never
// scrolled to.
func TestTabsRest(t *testing.T) {
	rest := layout.Fit{
		Preferred: layout.Label{NodeBase: layout.NodeBase{ID: "where", W: layout.Grow(1)}, Text: "internal › app", Truncate: true},
		Fallback:  &layout.Spacer{},
		MinWidth:  layout.Fixed(6),
	}
	split := Action{ID: "split", Glyph: "◫"}.Layout()
	for _, scroll := range []bool{false, true} {
		for _, end := range [][]layout.Node{nil, {split}} {
			strip := Tabs{ID: "s", Scroll: scroll, Tabs: []Tab{{ID: "a", Label: "a.go"}}, Rest: rest, End: end}
			c := layout.Compose(strip.Layout(), 40, 1)
			a, r := c.Rects["a"], c.Rects["where"]
			want := 40 - 1 // the strip's end
			if end != nil {
				want = c.Rects["split"].X - 1
			}
			if r.X != a.X+a.W+1 || r.X+r.W != want {
				t.Errorf("scroll %v end %v: rest %+v after the tab %+v, want it to end at %d", scroll, end != nil, r, a, want)
			}
			if scroll && c.Rects[strip.ContentID()].W > c.Rects[strip.ViewID()].W {
				t.Errorf("scroll %v end %v: the rest made the strip scroll", scroll, end != nil)
			}
			// What is left is under the minimum: the rest goes.
			n := a.W + 1 + 5 + 1 + (40 - want - 1)
			if _, ok := layout.Compose(strip.Layout(), n, 1).Rects["where"]; ok {
				t.Errorf("scroll %v end %v: the rest stayed in 5 columns", scroll, end != nil)
			}
			if _, ok := layout.Compose(strip.Layout(), n+1, 1).Rects["where"]; !ok {
				t.Errorf("scroll %v end %v: the rest went in 6 columns", scroll, end != nil)
			}
		}
	}
	// Tabs that fill the strip leave no rest.
	strip := Tabs{ID: "s", Scroll: true, Fill: true, Tabs: []Tab{{ID: "a", Label: "a.go"}}, Rest: rest}
	if _, ok := layout.Compose(strip.Layout(), 40, 1).Rects["where"]; ok {
		t.Error("a filled strip kept its rest")
	}
	// In points too.
	r := layout.LayoutScene(Tabs{ID: "s", Scroll: true, Tabs: []Tab{{ID: "a", Label: "a"}}, Rest: rest}.Layout(), 400, 36, points).Rects["where"]
	if r.X+r.W != 400-points.Step {
		t.Errorf("points: the rest ends at %v", r.X+r.W)
	}
}

func cellRects(r map[string]layout.Rect) map[string]layout.PointRect {
	out := map[string]layout.PointRect{}
	for k, v := range r {
		out[k] = layout.PointRect{X: float64(v.X), Y: float64(v.Y), W: float64(v.W), H: float64(v.H)}
	}
	return out
}

// Trailing nodes sit in the middle of the strip's height, as the tabs'
// labels do.
func TestTabsTrailingCentered(t *testing.T) {
	strip := Tabs{Tabs: []Tab{{ID: "a", Label: "main.go"}}, Trailing: []layout.Node{layout.Label{Text: "cmd › demo"}}}
	s := layout.LayoutScene(strip.Layout(), 600, 36, points)
	var ys []float64
	for _, op := range s.Ops {
		if text, ok := op.(layout.TextOp); ok {
			ys = append(ys, text.Rect.Y+text.Rect.H/2)
			if text.Rect.H >= 36 { // stretched: its text would draw at the top
				t.Errorf("%q stretched to the strip's height", text.Text)
			}
		}
	}
	if len(ys) != 2 || ys[0] != ys[1] {
		t.Errorf("label centers %v, want one line", ys)
	}
}

// A tree row's chevron sits inside the row's left padding, not on its edge,
// and a leaf keeps the chevron's room so its icon lines up with a folder's.
func TestTreeRowDisclosure(t *testing.T) {
	col := layout.Col{Children: []layout.Node{
		ListRow{ID: "dir", Icon: layout.IconFolder, Title: "cmd", Disclosure: DisclosureOpen}.Layout(),
		ListRow{ID: "file", Icon: layout.IconFile, Title: "main.go", Disclosure: DisclosureLeaf, TitleColor: layout.ColorSecondary}.Layout(),
	}}
	s := layout.LayoutScene(col, 300, 100, points)
	var icons []layout.IconOp
	for _, op := range s.Ops {
		if i, ok := op.(layout.IconOp); ok {
			icons = append(icons, i)
		}
	}
	// dir: chevron, folder; file: blank, file.
	if len(icons) < 3 {
		t.Fatalf("%d icons drawn", len(icons))
	}
	row := s.Rects["dir"]
	if chev := icons[0]; chev.Name != layout.IconDisclosureOpen || chev.Rect.X < row.X+points.Step {
		t.Errorf("chevron %+v at the row's edge (row x %v)", chev, row.X)
	}
	var folder, file layout.IconOp
	for _, i := range icons {
		switch i.Name {
		case layout.IconFolder:
			folder = i
		case layout.IconFile:
			file = i
		}
	}
	if folder.Rect.X != file.Rect.X {
		t.Errorf("leaf icon at %v, folder icon at %v", file.Rect.X, folder.Rect.X)
	}
	// Still clickable with a dimmed title.
	if !(ListRow{TitleColor: layout.ColorDisabled}.Layout().(layout.Row).Box.Interactive) {
		t.Error("a dimmed row stopped hovering")
	}
	// Terminal: "▾" one cell in, after the padding.
	c := layout.Compose(col, 30, 2)
	if !strings.HasPrefix(stripANSI(c.Frame), " ▾") {
		t.Errorf("cells: %q", c.Frame)
	}
}

// A tree's row draws a line for each folder above it under that folder's
// chevron, unbroken from row to row, and marks the one asked for.
func TestTreeRowGuides(t *testing.T) {
	rows := []layout.Node{
		ListRow{ID: "a", Icon: layout.IconFolderOpen, Title: "a", Disclosure: DisclosureOpen, Level: 1}.Layout(),
		ListRow{ID: "b", Icon: layout.IconFolderOpen, Title: "b", Disclosure: DisclosureOpen, Level: 2, DisclosureID: "chevron"}.Layout(),
		ListRow{ID: "c", Icon: layout.IconVue, IconColor: layout.ColorGreen, Title: "c.vue", Disclosure: DisclosureLeaf, Level: 3, LitLevel: 2}.Layout(),
		ListRow{ID: "d", Icon: layout.IconVue, IconColor: layout.ColorGreen, Title: "d.vue", TitleColor: layout.ColorDisabled, Disclosure: DisclosureLeaf, Level: 3}.Layout(),
	}
	s := layout.LayoutScene(layout.Col{Children: rows}, 300, 200, points)
	var lines, lit []layout.PointRect
	var icons []layout.IconOp
	for _, op := range s.Ops {
		switch op := op.(type) {
		case layout.BoxOp:
			if op.Rect.W == 1 {
				lines = append(lines, op.Rect)
				if op.Box.Fill == layout.FillAccent {
					lit = append(lit, op.Rect)
				}
			}
		case layout.IconOp:
			if op.Name != layout.IconBlank {
				icons = append(icons, op)
			}
		}
	}
	if len(lines) != 5 || len(lit) != 1 {
		t.Fatalf("%d lines, %d marked; want 0+1+2+2 and one", len(lines), len(lit))
	}
	c, d := s.Rects["c"], s.Rects["d"]
	if lit[0].Y != c.Y || lit[0].H != c.H {
		t.Errorf("line %+v does not fill its row %+v", lit[0], c)
	}
	chevron := s.Rects["chevron"]
	if mid := chevron.X + chevron.W/2; math.Abs(lit[0].X+0.5-mid) > 1 {
		t.Errorf("line at %v, its folder's chevron centred at %v", lit[0].X, mid)
	}
	if got := icons[len(icons)-2]; got.Style.Color != layout.ColorGreen || got.Rect.Y < c.Y {
		t.Errorf("icon %+v, want its own color", got)
	}
	if got := icons[len(icons)-1]; got.Style.Color != layout.ColorDisabled || got.Rect.Y < d.Y {
		t.Errorf("a dimmed row's icon %+v keeps its color", got)
	}
	// Cells: as an indented row has always been.
	for i, r := range []ListRow{{Title: "a", Disclosure: DisclosureOpen}, {Title: "b", Disclosure: DisclosureOpen, Indent: 2}, {Title: "c.vue", Disclosure: DisclosureLeaf, Indent: 4}} {
		want := layout.Compose(r.Layout(), 30, 1).Frame
		r.Level, r.Indent = r.Indent/2+1, 0
		if got := layout.Compose(r.Layout(), 30, 1).Frame; got != want {
			t.Errorf("row %d in cells %q, want %q", i, got, want)
		}
	}
}

func stripANSI(s string) string { return ansi.Strip(s) }

// A pane header's Body sits between the title and the actions and takes
// the room; Active brightens the caption.
func TestPaneHeaderBodyAndActive(t *testing.T) {
	h := PaneHeader{ID: "h", Title: "Terminal", Active: true,
		Body:    layout.Label{NodeBase: layout.NodeBase{ID: "body"}, Text: "zsh"},
		Actions: []layout.Node{Action{ID: "hide", Icon: layout.IconChevronDown}.Layout()}}
	s := layout.LayoutScene(h.Layout(), 400, 36, points)
	body, hide := s.Rects["body"], s.Rects["hide"]
	if body.X <= 0 || hide.X <= body.X || hide.X+hide.W > 400 {
		t.Errorf("body %+v, action %+v", body, hide)
	}
	cap := h.Layout().(layout.Row).Children[0].(layout.Label)
	if cap.Style.Color != layout.ColorPrimary {
		t.Errorf("active caption %+v", cap.Style)
	}
}

// Inline empty states sit at the top left and wrap their hint.
func TestInlineEmptyState(t *testing.T) {
	e := EmptyState{ID: "e", Title: "No agent sessions", Hint: "Run claude in a terminal; its sessions show here with their state.", Inline: true}
	s := layout.LayoutScene(layout.Col{Children: []layout.Node{e.Layout(), layout.NewSpacer()}}, 200, 400, points)
	var hint layout.TextOp
	for _, op := range s.Ops {
		if t, ok := op.(layout.TextOp); ok && t.Wrap {
			hint = t
		}
	}
	if hint.Text == "" || hint.Rect.W > 200 {
		t.Fatalf("hint not wrapped: %+v", hint)
	}
	if r := s.Rects["e"]; r.Y != 0 || r.H > 200 {
		t.Errorf("inline state %+v, want at the top, content-tall", r)
	}
}

// A dimmed row reads normally while it is the focused selection.
func TestDimmedRowSelected(t *testing.T) {
	r := ListRow{Title: "build", TitleColor: layout.ColorDisabled, Selected: true, Active: true}.Layout().(layout.Row)
	for _, k := range r.Children {
		if l, ok := k.(layout.Label); ok && l.Style.Color == layout.ColorDisabled {
			t.Errorf("selected title still disabled-grey: %+v", l.Style)
		}
	}
}

// A pane header stands on its pane like a tab bar: top corners round.
func TestPaneHeaderRoundsItsTop(t *testing.T) {
	b := PaneHeader{Title: "Files"}.Layout().(layout.Row).Box
	if !b.Round || b.Flat != layout.SideBottom || b.Fill != layout.FillChrome {
		t.Fatalf("pane header box %+v", b)
	}
}

// An inline empty state sits in a pane body, which owns the inset
// (layout.NodeBase.PanePadding): it adds none of its own.
func TestInlineEmptyStateLeavesTheInsetToItsPane(t *testing.T) {
	col := EmptyState{Title: "Nothing", Hint: "Here", Inline: true}.Layout().(layout.Col)
	if nb := col.NodeBase; nb.Pad != 0 || nb.PadTop != 0 || nb.PadLeft != 0 || nb.PadRight != 0 || nb.PadBottom != 0 {
		t.Errorf("inline empty state pads itself: %+v", nb)
	}
}

// An unfocused strip marks its active tab with a neutral edge, so the
// focused pane's tab is the only accented one.
func TestUnfocusedTabsMarkTheActiveTabQuietly(t *testing.T) {
	edge := func(tabs Tabs) layout.Box {
		row := tabs.Layout().(layout.Row)
		for _, k := range row.Children {
			if r, ok := k.(layout.Row); ok && r.ID == "t0" {
				return r.Box
			}
		}
		t.Fatalf("no tab t0 in %+v", row)
		return layout.Box{}
	}
	tabs := Tabs{ID: "tabs", Active: 0, Tabs: []Tab{{ID: "t0", Label: "a"}, {ID: "t1", Label: "b"}}}
	if b := edge(tabs); b.Edge != layout.SideTop || b.EdgeFill != layout.FillNone {
		t.Errorf("focused: edge %v fill %v, want the accent", b.Edge, b.EdgeFill)
	}
	tabs.Unfocused = true
	if b := edge(tabs); b.Edge != layout.SideTop || b.EdgeFill != layout.FillBorder {
		t.Errorf("unfocused: edge %v fill %v, want FillBorder", b.Edge, b.EdgeFill)
	}
}

// Tabs with a Ground stand apart: each in that fill, the active one too,
// with a plain gap between and nothing behind them.
func TestTabsOnTheirOwnGround(t *testing.T) {
	strip := Tabs{ID: "s", Active: 1, Ground: layout.FillShade, Tabs: []Tab{{ID: "a", Label: "a"}, {ID: "b", Label: "b"}}}
	row := strip.Layout().(layout.Row)
	if row.Box.Fill != layout.FillNone {
		t.Errorf("strip fill %v", row.Box.Fill)
	}
	a, gap, b := row.Children[0].(layout.Row), row.Children[1].(layout.Col), row.Children[2].(layout.Row)
	if a.Box.Fill != layout.FillShade || b.Box.Fill != layout.FillShade || b.Box.Edge != layout.SideTop || a.Box.Edge != layout.SideNone {
		t.Errorf("tabs %+v, %+v", a.Box, b.Box)
	}
	if gap.Box.Fill != layout.FillNone || gap.W != layout.Points(DetachedTabGap) || strip.Gap() != DetachedTabGap || (Tabs{}).Gap() != TabGap {
		t.Errorf("gap %+v", gap)
	}
}

func TestPlainTabsAreNotBold(t *testing.T) {
	for _, plain := range []bool{false, true} {
		row := Tabs{ID: "s", Plain: plain, Tabs: []Tab{{ID: "a", Label: "a"}}}.Layout().(layout.Row)
		label := row.Children[0].(layout.Row).Children[0].(layout.Label)
		if label.Style.Role == layout.TextStrong || label.Style.Bold {
			t.Errorf("plain %v: style %+v", plain, label.Style)
		}
	}
}

// An unsaved tab's icon and dot are in the warning color.
func TestModifiedTabIsMarked(t *testing.T) {
	row := Tabs{ID: "s", Active: -1, Tabs: []Tab{{ID: "a", Label: "a", Icon: layout.IconFile, Close: "x", Modified: true}}}.Layout().(layout.Row)
	parts := row.Children[0].(layout.Row).Children
	dot := parts[len(parts)-1].(layout.Row).Children[1].(layout.Icon)
	if c := parts[0].(layout.Icon).Style.Color; c != layout.ColorWarning || dot.Style.Color != layout.ColorWarning {
		t.Errorf("icon %v dot %v", c, dot.Style.Color)
	}
}

func TestBareHeaderHasNoFill(t *testing.T) {
	if f := (PaneHeader{Title: "a", Bare: true}).Layout().(layout.Row).Box.Fill; f != layout.FillNone {
		t.Errorf("fill %v", f)
	}
}

func TestListRowWeights(t *testing.T) {
	for _, c := range []struct {
		row  ListRow
		bold bool
	}{
		{ListRow{Title: "a"}, false},
		{ListRow{Title: "a", Selected: true, Active: true}, false},
		{ListRow{Title: "a", Selected: true, Active: true, Plain: true}, false},
		{ListRow{Title: "a", Plain: true, Strong: true}, true},
	} {
		style := c.row.Layout().(layout.Row).Children[0].(layout.Label).Style
		if bold := style.Role == layout.TextStrong; bold != c.bold {
			t.Errorf("%+v: %+v", c.row, style)
		}
	}
}

// A pane's title starts where its contents do: in line with a Divider's
// title in the body under it, in a window and in a terminal.
func TestPaneHeaderTitleLinesUpWithItsContents(t *testing.T) {
	pane := layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(40), H: layout.Fixed(10)}, Children: []layout.Node{
		PaneHeader{Title: "Agents", Bare: true}.Layout(),
		layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1), PanePadding: true}, Children: []layout.Node{
			Divider{Title: "Elsewhere"}.Layout(),
		}},
	}}
	find := func(sc layout.Scene, text string) float64 {
		for _, op := range sc.Ops {
			if t, ok := op.(layout.TextOp); ok && strings.EqualFold(t.Text, text) {
				return t.Rect.X
			}
		}
		return -1
	}
	sc := layout.LayoutScene(pane, 400, 300, layout.Metrics{Column: 8, Line: 16, Step: 8, DefaultPadding: true})
	if a, e := find(sc, "Agents"), find(sc, "Elsewhere"); a < 0 || a != e {
		t.Fatalf("window: title at %v, divider's at %v", a, e)
	}
	frame, _ := layout.SolveAndCompose(pane, 40, 10)
	lines := strings.Split(ansi.Strip(frame), "\n")
	at := func(text string) int {
		for _, l := range lines {
			if i := strings.Index(strings.ToLower(l), strings.ToLower(text)); i >= 0 {
				return i
			}
		}
		return -1
	}
	if a, e := at("Agents"), at("Elsewhere"); a < 0 || a != e {
		t.Fatalf("terminal: title at %d, divider's at %d", a, e)
	}
}

// A toggle button is a control-sized square in a window, selected while
// on, with its tooltip and focus; in a terminal, its label on one line,
// strong while on.
func TestToggleButton(t *testing.T) {
	row := layout.Row{Children: []layout.Node{
		ToggleButton{ID: "case", Label: "Aa", Tooltip: "Match case", On: true}.Layout(),
		ToggleButton{ID: "word", Label: "W", Tooltip: "Whole words", Focused: true}.Layout(),
		ToggleButton{ID: "dots", Label: "•", Icon: layout.IconDot}.Layout(),
	}}
	s := layout.LayoutScene(row, 300, 100, points)
	for _, id := range []string{"case", "word", "dots"} {
		if r := s.Rects[id]; r.W != 34 || r.H != 34 {
			t.Errorf("%s is %vx%v, want a 34pt square", id, r.W, r.H)
		}
	}
	selected := map[string]bool{}
	controls := map[string]layout.ControlOp{}
	for _, op := range s.Ops {
		switch op := op.(type) {
		case layout.BoxOp:
			if op.ID != "" {
				selected[op.ID] = op.Box.Fill == layout.FillInset // pressed in while on
				if !op.Box.Round || !op.Box.Interactive {
					t.Errorf("%s box %+v: want round and interactive (the hover wash)", op.ID, op.Box)
				}
			}
		case layout.ControlOp:
			controls[op.ID] = op
		}
	}
	if !selected["case"] || selected["word"] {
		t.Errorf("inset = %v, want only the one that is on", selected)
	}
	if c := controls["case"]; !c.Plain || c.Label != "Aa" || c.Style.Role != layout.TextBody || c.Focused {
		t.Errorf("case control = %+v", c)
	}
	if c := controls["word"]; c.Style.Color != layout.ColorSecondary || !c.Focused {
		t.Errorf("word control = %+v", c)
	}
	if c := controls["dots"]; c.Icon != layout.IconDot {
		t.Errorf("dots icon = %v", c.Icon)
	}
	r := s.Rects["case"]
	if tip := s.TooltipAt(r.X+r.W/2, r.Y+r.H/2); tip != "Match case" {
		t.Errorf("tooltip %q", tip)
	}

	c := layout.Compose(row, 40, 3)
	for _, id := range []string{"case", "word", "dots"} {
		if r := c.Rects[id]; r.H != 1 || r.W == 0 {
			t.Errorf("cells %s = %+v, want one line", id, r)
		}
	}
	if line := ansi.Strip(strings.Split(c.Frame, "\n")[0]); !strings.Contains(line, "Aa") || !strings.Contains(line, "W") || !strings.Contains(line, "•") {
		t.Errorf("terminal row %q", line)
	}
	if n := (ToggleButton{Label: "x"}).Layout().(layout.Button); n.Box.Interactive {
		t.Error("a toggle without an ID takes the pointer")
	}
}

// A stacked setting puts its control on its own line, under the name and
// description, starting where they do.
func TestSettingStacked(t *testing.T) {
	ctrl := layout.Button{NodeBase: layout.NodeBase{ID: "ctrl"}, Label: "Pick"}
	for _, stacked := range []bool{false, true} {
		n := Setting{ID: "set", Name: "Font", Description: "The family.", Control: ctrl, Stacked: stacked}.Layout()
		frame, rects := layout.SolveAndCompose(n, 80, 6)
		lines := strings.Split(ansi.Strip(frame), "\n")
		row, c := rects["set"], rects["ctrl"]
		nameY := -1
		for i, l := range lines {
			if strings.Contains(l, "Font") {
				nameY = i
				break
			}
		}
		if !stacked && (c.X < 20 || c.Y < row.Y || c.Y >= row.Y+row.H) {
			t.Fatalf("beside: control at %+v, row %+v:\n%s", c, row, frame)
		}
		if stacked && (c.Y <= nameY+1 || c.X != row.X+1) {
			t.Fatalf("stacked: control at %+v, name on line %d:\n%s", c, nameY, frame)
		}
	}
}

// A row too narrow for its control column and some text stacks by itself.
func TestSettingStacksWhenNarrow(t *testing.T) {
	ctrl := layout.Button{NodeBase: layout.NodeBase{ID: "ctrl"}, Label: "Pick"}
	n := Setting{ID: "set", Name: "Font", Description: "The family.", Control: ctrl}.Layout()
	_, rects := layout.SolveAndCompose(n, 40, 8)
	if c := rects["ctrl"]; c.Y == 0 || c.X != rects["set"].X+1 {
		t.Fatalf("40 columns: control at %+v, want under the text", c)
	}
}

// resetIf is a reset action while on, as an app shows one for a changed
// value.
func resetIf(on bool, id string) layout.Node {
	if !on {
		return nil
	}
	return ResetAction(id, "Reset to default")
}

// A change to a setting moves nothing: its text wraps as before, its
// control stays put and only the reset shows in its gutter; and every row's
// control ends at the same edge, whatever its width and whether or not it
// has a reset (b has none).
func TestSettingModifiedMovesNothing(t *testing.T) {
	long := "A description long enough to wrap onto a second line beside its control, and further."
	rows := func(modified bool) map[string]layout.Rect {
		col := layout.Col{Children: []layout.Node{
			Setting{ID: "a", Name: "Wrap", Description: long, Modified: modified, Reset: resetIf(modified, "a.reset"),
				Control: layout.Toggle{NodeBase: layout.NodeBase{ID: "a.ctl"}, Kind: layout.ToggleSwitch}}.Layout(),
			Setting{ID: "b", Name: "Width", Description: "Columns.", Modified: modified,
				Control: layout.Button{NodeBase: layout.NodeBase{ID: "b.ctl"}, Label: "Pick a value"}}.Layout(),
		}}
		_, r := layout.SolveAndCompose(col, 100, 20)
		return r
	}
	before, after := rows(false), rows(true)
	for _, id := range []string{"a", "a.ctl", "b", "b.ctl"} {
		if before[id] != after[id] {
			t.Errorf("%s moved: %+v → %+v", id, before[id], after[id])
		}
	}
	if _, ok := before["a.reset"]; ok {
		t.Error("reset shown for a default value")
	}
	if _, ok := after["a.reset"]; !ok {
		t.Error("no reset for a changed value")
	}
	a, b := after["a.ctl"], after["b.ctl"]
	if a.X+a.W != b.X+b.W {
		t.Errorf("controls end at %d and %d", a.X+a.W, b.X+b.W)
	}
}

// In a Gutter section the reset is a small round button inside the card's
// right margin, level with its row's control, and every row's control ends
// at one edge, with a reset or without, beside its text or stacked under
// it.
func TestSettingResetInsideTheCard(t *testing.T) {
	row := func(id string, modified, stacked bool) layout.Node {
		return Setting{ID: id, Name: "Name", Description: "What it does.", Modified: modified, Reset: resetIf(modified, id+".reset"), Stacked: stacked,
			Control: layout.Button{NodeBase: layout.NodeBase{ID: id + ".ctl", W: layout.Points(60), H: layout.ControlSize()}, Label: "Pick"}}.Layout()
	}
	tree := WithGutter(layout.Label{NodeBase: layout.NodeBase{ID: "tree", W: layout.Grow(1)}, Text: "tree"})
	sec := Section{ID: "s", Card: true, Gutter: true, Children: []layout.Node{row("a", true, false), row("b", false, false), row("c", true, true), tree}}.Layout()
	sc := layout.LayoutScene(sec, 600, 400, points)
	var card layout.PointRect
	var reset *layout.BoxOp
	for _, op := range sc.Ops {
		if b, ok := op.(layout.BoxOp); ok {
			switch {
			case b.Box.Fill == layout.FillTint:
				card = b.Rect
			case b.ID == "a.reset":
				reset = &b
			}
		}
	}
	edge := card.X + card.W
	if s := sc.Rects["s"]; s.X+s.W != edge {
		t.Errorf("the card ends %v short of the section, want it to span it", s.X+s.W-edge)
	}
	a, b := sc.Rects["a.ctl"], sc.Rects["b.ctl"]
	if reset == nil || reset.Rect.X+reset.Rect.W > edge-points.Step || reset.Rect.X <= a.X+a.W || reset.Rect.W != settingResetPoints || reset.Rect.H != settingResetPoints || !reset.Box.Pill {
		t.Fatalf("reset %+v, want a %v-point circle between the control's end %v and a step inside the card's edge %v", reset, float64(settingResetPoints), a.X+a.W, edge)
	}
	if a.X+a.W != b.X+b.W || edge-(a.X+a.W) != settingGutterW+points.Step {
		t.Errorf("controls end at %v and %v, want the row's step and the gutter inside the card's edge %v", a.X+a.W, b.X+b.W, edge)
	}
	mid := func(r layout.PointRect) float64 { return r.Y + r.H/2 }
	if c := sc.Rects["c.reset"]; c.X != reset.Rect.X || mid(c) != mid(sc.Rects["c.ctl"]) {
		t.Errorf("a stacked row's reset at %+v, want beside its row at x %v, level with its control %+v", c, reset.Rect.X, sc.Rects["c.ctl"])
	}
	if mid(reset.Rect) != mid(a) {
		t.Errorf("reset at %+v, want level with its control %+v", reset.Rect, a)
	}
	if _, ok := sc.Rects["b.reset"]; ok {
		t.Error("reset shown for a default value")
	}
	if tr := sc.Rects["tree"]; edge-(tr.X+tr.W) != settingGutterW {
		t.Errorf("a row WithGutter ends at %v, want the gutter inside the card's edge %v", tr.X+tr.W, edge)
	}
}

// A card section sets its rows on a raised surface with a hairline between
// them in a GUI, and keeps a blank line between them in a terminal.
func TestSectionCard(t *testing.T) {
	sec := Section{ID: "s", Title: "Window", Card: true, Children: []layout.Node{
		layout.Label{NodeBase: layout.NodeBase{ID: "a"}, Text: "one"},
		layout.Label{NodeBase: layout.NodeBase{ID: "b"}, Text: "two"},
	}}.Layout()
	_, rects := layout.SolveAndCompose(sec, 30, 10)
	if gap := rects["b"].Y - rects["a"].Y; gap != 2 {
		t.Fatalf("terminal: rows %d apart, want a blank line between", gap)
	}
	sc := layout.LayoutScene(sec, 300, 300, layout.Metrics{Column: 8, Line: 16, Step: 8, DefaultPadding: true})
	raised, lines := 0, 0
	for _, op := range sc.Ops {
		if b, ok := op.(layout.BoxOp); ok {
			switch b.Box.Fill {
			case layout.FillTint:
				raised++
			case layout.FillPressed:
				if b.Rect.H == 1 {
					lines++
				}
			}
		}
	}
	if raised != 1 || lines != 1 {
		t.Fatalf("window: %d tinted cards, %d hairlines", raised, lines)
	}
}

// A Chip is one line tall, a click target, and as tall as a Badge beside
// it in a window.
func TestChip(t *testing.T) {
	row := layout.Row{Children: []layout.Node{
		Badge{Text: "Working", Tone: ToneInfo}.Layout(),
		Chip{ID: "files", Text: "3 files"}.Layout(),
		Chip{ID: "resume", Text: "Resume", Icon: layout.IconPlay, Glyph: "▶"}.Layout(),
	}}
	c := layout.Compose(row, 60, 3)
	for _, id := range []string{"files", "resume"} {
		if r, ok := c.Rects[id]; !ok || r.H != 1 {
			t.Errorf("%s: %+v in cells", id, r)
		}
	}
	if got := ansi.Strip(c.Frame); !strings.Contains(got, " 3 files ") || !strings.Contains(got, " ▶ Resume") {
		t.Errorf("cells: %q", got)
	}
	s := layout.LayoutScene(row, 600, 100, points)
	if s.Rects["files"].H != s.Rects["resume"].H || s.Rects["files"].H == 0 {
		t.Errorf("points: %+v %+v", s.Rects["files"], s.Rects["resume"])
	}
}

func TestFileTypeIconsHaveTheirOwnTerminalGlyphs(t *testing.T) {
	seen := map[string]layout.IconName{}
	for name := layout.IconMarkdown; name <= layout.IconText; name++ {
		g := glyph(name)
		if g == "•" || ansi.StringWidth(g) < 1 || ansi.StringWidth(g) > 2 {
			t.Errorf("icon %d glyph %q: want its own, one or two cells", name, g)
		}
		if other, dup := seen[g]; dup {
			t.Errorf("icons %d and %d share the glyph %q", other, name, g)
		}
		seen[g] = name
		if c := layout.Compose(Icon(name, layout.ColorSecondary), 4, 1); !strings.Contains(c.Frame, g) {
			t.Errorf("icon %d draws %q in a terminal, want %q", name, c.Frame, g)
		}
	}
}

// InsertAt draws the insertion line of a tab being dropped in the strip:
// an accent bar between the tabs at that slot, or before the first and
// after the last, in both hosts and both of AutoFill's branches.
func TestTabsInsertAt(t *testing.T) {
	strip := func(slot *int, autoFill bool) Tabs {
		return Tabs{ID: "tabs", AutoFill: autoFill, InsertAt: slot, Tabs: []Tab{{ID: "a", Label: "main.go"}, {ID: "b", Label: "go.mod"}}}
	}
	for slot := range 3 {
		for _, autoFill := range []bool{false, true} {
			for host, rects := range map[string]map[string]layout.PointRect{
				"points": layout.LayoutScene(strip(&slot, autoFill).Layout(), 600, 36, points).Rects,
				"cells":  cellRects(layout.Compose(strip(&slot, autoFill).Layout(), 60, 1).Rects),
			} {
				in, a, b := rects["tabs.insert"], rects["a"], rects["b"]
				var ok bool
				switch slot {
				case 0:
					ok = in.X+in.W <= a.X
				case 1:
					ok = a.X+a.W <= in.X && in.X+in.W <= b.X
				case 2:
					ok = b.X+b.W <= in.X
				}
				if in.W <= 0 || in.H <= 0 || !ok {
					t.Errorf("%s slot %d autoFill %v: line %+v, tabs %+v %+v", host, slot, autoFill, in, a, b)
				}
			}
		}
	}
	one, before, past := 1, -1, 3
	s := layout.LayoutScene(strip(&one, false).Layout(), 600, 36, points)
	found := false
	for _, op := range s.Ops {
		if box, ok := op.(layout.BoxOp); ok && box.Rect == s.Rects["tabs.insert"] {
			found = box.Box.Fill == layout.FillAccentMark && box.Rect.W >= 2
		}
	}
	if !found {
		t.Error("the line is not a 2pt accent bar")
	}
	for _, slot := range []*int{nil, &before, &past} {
		if _, ok := layout.LayoutScene(strip(slot, false).Layout(), 600, 36, points).Rects["tabs.insert"]; ok {
			t.Errorf("slot %v drew a line", slot)
		}
	}
}

func TestOutlineIconHasItsOwnGlyph(t *testing.T) {
	g := glyph(layout.IconOutline)
	for name := layout.IconNone; name < layout.IconOutline; name++ {
		if glyph(name) == g {
			t.Fatalf("IconOutline's glyph %q is icon %d's too", g, name)
		}
	}
}

// Background tabs are set back by the Inactive wash, on a Ground or not;
// the shown tab keeps its surface.
func TestBackgroundTabsAreWashed(t *testing.T) {
	for _, ground := range []layout.Fill{layout.FillNone, layout.FillShade} {
		row := Tabs{ID: "s", Active: 1, Ground: ground, Tabs: []Tab{{ID: "a", Label: "a"}, {ID: "b", Label: "b"}}}.Layout().(layout.Row)
		var boxes []layout.Box
		for _, c := range row.Children {
			if r, ok := c.(layout.Row); ok {
				boxes = append(boxes, r.Box)
			}
		}
		if len(boxes) != 2 || boxes[0].Wash != layout.FillInactive || boxes[1].Wash != layout.FillNone || boxes[0].Fill != ground {
			t.Errorf("ground %v: boxes %+v", ground, boxes)
		}
	}
}

// A composed menu control's chevron ends it as a menu button's does, in a
// slot of its own: as much room before its box as after it, its ink as
// far from the right edge as the leading icon's from the left.
func TestMenuChevronMirrorsTheLeadingIcon(t *testing.T) {
	for _, d := range []theme.Density{theme.Compact, theme.Regular, theme.Comfortable} {
		m := points
		m.Sizes = theme.Default().With(theme.Seeds{Density: d}).Size
		row := layout.Row{NodeBase: layout.NodeBase{ID: "b", Gap: 1, PadLeft: 1, PadRight: 1}, Align: layout.AlignCenter, Children: []layout.Node{
			Icon(layout.IconBranch, layout.ColorSecondary), layout.Label{Text: "main"}, MenuChevron(false, layout.ColorSecondary),
		}}
		s := layout.LayoutScene(layout.Col{Align: layout.AlignStart, Children: []layout.Node{row}}, 300, 60, m)
		var icons []layout.IconOp
		var label layout.PointRect
		for _, op := range s.Ops {
			switch o := op.(type) {
			case layout.IconOp:
				icons = append(icons, o)
			case layout.TextOp:
				label = o.Rect
			}
		}
		b := s.Rects["b"]
		if len(icons) != 2 || icons[1].Name != layout.IconChevronDown || icons[1].Rect.W != menuChevronBox {
			t.Fatalf("density %v: icons %+v", d, icons)
		}
		lead, chev := icons[0].Rect, icons[1].Rect
		if left, right := lead.X-b.X, b.X+b.W-(chev.X+chev.W); right != left+menuChevronEnd {
			t.Errorf("density %v: icon box %v in from the left, chevron's %v from the right; want %v more", d, left, right, menuChevronEnd)
		}
		if gap, right := chev.X-(label.X+label.W), b.X+b.W-(chev.X+chev.W); gap != right {
			t.Errorf("density %v: chevron %v after the label, %v from the edge", d, gap, right)
		}
	}
	if got := MenuChevron(true, layout.ColorSecondary).(layout.Row).Children[1].(layout.Icon); got.Name != layout.IconChevronUp || got.Text != "▴" {
		t.Errorf("up chevron %+v", got)
	}
}

func TestTabsKeepWeightWhenActive(t *testing.T) {
	for _, active := range []int{0, 1} {
		sc := layout.LayoutScene(layout.Col{Children: []layout.Node{Tabs{ID: "strip", Tabs: []Tab{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, Active: active}.Layout()}}, 500, 200, points)
		if h := sc.Rects["strip"].H; h != 36 {
			t.Errorf("strip height %v", h)
		}
		for _, op := range sc.Ops {
			if text, ok := op.(layout.TextOp); ok && (text.Style.Bold || text.Style.Role == layout.TextStrong) {
				t.Errorf("active %d changes weight of %s", active, text.Text)
			}
		}
	}
}
