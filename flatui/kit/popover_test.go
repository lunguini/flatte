package kit

import (
	"math"
	"strings"
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/theme"
)

// proportional measures text as a window's UI font would: letters of
// different widths, bold ones wider.
func proportional() layout.Metrics {
	m := points
	m.MeasureText = func(text string, s layout.TextStyle, _ float64) (float64, float64) {
		w := 0.0
		for _, r := range text {
			switch r {
			case 'i', 'l', 't':
				w += 3
			case 'm', 'w':
				w += 11
			default:
				w += 7
			}
		}
		if s.Bold {
			w *= 1.1
		}
		return w, 16
	}
	return m
}

func completionRows() []ListRow {
	return []ListRow{
		{ID: "a", Title: "Print", Detail: "func(a ...any)", Code: true, Selected: true, Active: true},
		{ID: "b", Title: "Println", Detail: "func(a ...any) (n int, err error)", Code: true},
		{ID: "c", Title: "mm", Detail: "string", Code: true},
		{ID: "d", Title: "word", Code: true},
	}
}

// A popover's rows put their details in one column, whatever the titles'
// widths, in a terminal and a window.
func TestPopoverRowsLineUpTheirDetails(t *testing.T) {
	p := Popover{ID: "pop", Width: layout.Fixed(40), Rows: completionRows()}
	c := layout.Compose(p.Layout(), 60, 20)
	x := c.Rects[DetailID("a")].X
	for _, id := range []string{"b", "c"} {
		if got := c.Rects[DetailID(id)].X; got != x {
			t.Fatalf("terminal: %s's detail at %d, a's at %d\n%s", id, got, x, stripANSI(c.Frame))
		}
	}
	if title := c.Rects["b"].X + 2 + len("Println"); x < title {
		t.Fatalf("terminal: detail at %d over Println (ends %d)", x, title)
	}
	s := layout.LayoutScene(p.Layout(), 600, 400, proportional())
	px := s.Rects[DetailID("a")].X
	for _, id := range []string{"b", "c"} {
		if got := s.Rects[DetailID(id)].X; got != px {
			t.Fatalf("window: %s's detail at %v, a's at %v", id, got, px)
		}
	}
	if _, ok := s.Rects[DetailID("d")]; ok {
		t.Error("a row without a detail has a detail column")
	}
}

// A narrow list cuts the details and keeps the names.
func TestListRowDetailIsCutBeforeTheTitle(t *testing.T) {
	p := Popover{ID: "pop", Width: layout.Fixed(16), Rows: completionRows()}
	c := layout.Compose(p.Layout(), 60, 20)
	frame := stripANSI(c.Frame)
	if !strings.Contains(frame, "Println") || !strings.Contains(frame, "Print ") {
		t.Fatalf("names cut:\n%s", frame)
	}
	if d := c.Rects[DetailID("b")]; d.W >= len("func(a ...any) (n int, err error)") {
		t.Fatalf("detail not cut: %+v", d)
	}
}

// Code rows set their title, its runs and their detail in the code font;
// the selected one's title is bold code.
func TestListRowCode(t *testing.T) {
	rows := completionRows()
	rows[1].Runs = []layout.Run{{Text: "ƒ ", Style: layout.TextStyle{Color: layout.ColorSecondary}}, {Text: "Pr", Style: layout.TextStyle{Color: layout.ColorAccent, Bold: true}}, {Text: "intln"}}
	s := layout.LayoutScene(Popover{ID: "pop", Rows: rows}.Layout(), 600, 400, points)
	seen := map[string]layout.TextOp{}
	for _, op := range s.Ops {
		if op, ok := op.(layout.TextOp); ok {
			seen[op.ID] = op
			if len(op.Runs) > 0 {
				for _, r := range op.Runs {
					seen[r.Text] = layout.TextOp{Style: r.Style}
				}
				continue
			}
			seen[op.Text] = op
		}
	}
	if st := seen["Print"].Style; st.Role != layout.TextCode || !st.Bold {
		t.Errorf("selected title %+v", st)
	}
	if st := seen["mm"].Style; st.Role != layout.TextCode || st.Bold {
		t.Errorf("title %+v", st)
	}
	if st := seen["string"].Style; st.Role != layout.TextCode || st.Color != layout.ColorSecondary {
		t.Errorf("detail %+v", st)
	}
	for _, run := range []string{"ƒ ", "Pr", "intln"} {
		if st := seen[run].Style; st.Role != layout.TextCode {
			t.Errorf("run %q %+v", run, st)
		}
	}
	if st := seen["Pr"].Style; st.Color != layout.ColorAccent || !st.Bold {
		t.Errorf("a run's own style lost: %+v", st)
	}
}

// In a window a popover's rows stand a step in from its edges, so the
// selection's rounded fill floats inside it as a menu's does; a terminal
// keeps them against its border.
func TestPopoverRowsAreInset(t *testing.T) {
	p := Popover{ID: "pop", Width: layout.Fixed(30), Rows: completionRows()}
	s := layout.LayoutScene(p.Layout(), 600, 400, points)
	pop, a := s.Rects["pop"], s.Rects["a"]
	if a.X-pop.X < 4 || pop.X+pop.W-(a.X+a.W) < 4 || a.Y-pop.Y < 4 {
		t.Fatalf("row %+v in popover %+v", a, pop)
	}
	c := layout.Compose(p.Layout(), 60, 20)
	if cp, ca := c.Rects["pop"], c.Rects["a"]; ca.X != cp.X+1 || ca.Y != cp.Y+1 || ca.W != cp.W-2 {
		t.Fatalf("terminal row %+v in popover %+v", ca, cp)
	}
}

// A footer sits under the list past a hairline, its text as inset as the
// rows' text: a completion's documentation, a hint.
func TestPopoverFooter(t *testing.T) {
	doc := "Print formats using the default formats."
	p := Popover{ID: "pop", Width: layout.Fixed(30), Rows: completionRows(), Footer: doc}
	s := layout.LayoutScene(p.Layout(), 600, 400, points)
	var text layout.TextOp
	var rows []layout.TextOp
	for _, op := range s.Ops {
		if op, ok := op.(layout.TextOp); ok {
			switch op.Text {
			case doc:
				text = op
			case "Print":
				rows = append(rows, op)
			}
		}
	}
	last, pop := s.Rects["d"], s.Rects["pop"]
	if !text.Wrap || text.Style.Role != layout.TextMeta || text.Rect.Y < last.Y+last.H+4 || text.Rect.Y+text.Rect.H > pop.Y+pop.H-4 {
		t.Fatalf("footer %+v under %+v in %+v", text, last, pop)
	}
	if len(rows) != 1 || text.Rect.X != rows[0].Rect.X {
		t.Errorf("footer at x %v, a row's text at %+v", text.Rect.X, rows)
	}
	frame := stripANSI(layout.Compose(p.Layout(), 60, 20).Frame)
	if !strings.Contains(frame, "─────") || !strings.Contains(frame, "Print formats") {
		t.Errorf("terminal:\n%s", frame)
	}
}

// Rows with a Group get a caption over each group; a field heads the
// popover; Empty speaks for an empty list.
func TestPopoverGroupsFieldAndEmpty(t *testing.T) {
	field := layout.Input{NodeBase: layout.NodeBase{ID: "q", W: layout.Grow(1)}, Value: "ma"}
	p := Popover{ID: "pop", Width: layout.Fixed(30), Field: field, Rows: []ListRow{
		{ID: "f1", Title: "main.go", Group: "Files"}, {ID: "f2", Title: "map.go", Group: "Files"},
		{ID: "c1", Title: "Make", Group: "Commands"},
	}}
	c := layout.Compose(p.Layout(), 60, 20)
	frame := stripANSI(c.Frame)
	lines := strings.Split(frame, "\n")
	if f, r := c.Rects["q"], c.Rects["f1"]; f.Y >= r.Y || !strings.Contains(lines[r.Y-1], "FILES") {
		t.Fatalf("field %+v, first row %+v:\n%s", f, r, frame)
	}
	if r := c.Rects["c1"]; !strings.Contains(lines[r.Y-1], "COMMANDS") || strings.Count(frame, "FILES") != 1 {
		t.Fatalf("groups:\n%s", frame)
	}
	// The field is bare, a step in from its own edges: in a terminal its
	// text starts where it did with an edge cell, inside the border.
	if q, pop := c.Rects["q"], c.Rects["pop"]; q.X != pop.X+1 || q.W != pop.W-2 {
		t.Errorf("terminal field %+v in %+v", q, pop)
	}
	s := layout.LayoutScene(p.Layout(), 600, 400, points)
	in := points.Border + theme.Default().Size.MenuInset
	if q, pop := s.Rects["q"], s.Rects["pop"]; q.X-pop.X > in || q.W < pop.W-2*in || q.Y-pop.Y > in+(theme.Default().Size.Control-q.H)/2 {
		t.Errorf("window field %+v in %+v", q, pop)
	}
	for _, op := range s.Ops {
		if in, ok := op.(layout.InputOp); ok && in.ID == "q" && !in.Bare {
			t.Errorf("the popover's field is not bare: %+v", in)
		}
	}
	empty := stripANSI(layout.Compose(Popover{ID: "pop", Width: layout.Fixed(30), Field: field, Empty: "No matching files"}.Layout(), 60, 20).Frame)
	if !strings.Contains(empty, "No matching files") {
		t.Errorf("empty:\n%s", empty)
	}
}

// A later group's caption stands further off the rows above it than the
// first one does from the field.
func TestPopoverLaterGroupsStandOff(t *testing.T) {
	p := Popover{ID: "pop", Width: layout.Fixed(30), Rows: []ListRow{
		{ID: "f1", Title: "main.go", Group: "Files"}, {ID: "c1", Title: "Make", Group: "Commands"},
	}}
	s := layout.LayoutScene(p.Layout(), 600, 400, points)
	first := s.Rects["f1"].Y - s.Rects["pop"].Y
	later := s.Rects["c1"].Y - (s.Rects["f1"].Y + s.Rects["f1"].H)
	if later <= first-theme.Default().Size.MenuInset {
		t.Fatalf("a later group's caption takes %v, the first %v", later, first)
	}
}

// A popover of its content's width is as wide as its widest row's text,
// as the host measures it, its meta included.
func TestPopoverOfContentWidthFitsItsTitles(t *testing.T) {
	p := Popover{ID: "pop", Rows: []ListRow{
		{ID: "a", Icon: layout.IconFile, Title: "Organize imports"},
		{ID: "b", Icon: layout.IconFile, Title: "Fill struct", Meta: "not here"},
	}}
	m := proportional()
	s := layout.LayoutScene(p.Layout(), 800, 400, m)
	title, _ := m.MeasureText("Organize imports", layout.TextStyle{}, 0)
	if a := s.Rects["a"]; a.W < title+16 || a.W > title+80 {
		t.Fatalf("row %+v for a title %v wide", a, title)
	}
	c := layout.Compose(p.Layout(), 80, 20)
	if a := c.Rects["a"]; a.W < len("Organize imports")+2 || a.W > 30 {
		t.Fatalf("terminal row %+v", a)
	}
	if !strings.Contains(stripANSI(c.Frame), "not here") {
		t.Fatalf("meta cut:\n%s", stripANSI(c.Frame))
	}
}

// A content-width popover wider than the frame stays inside it and cuts
// its titles.
func TestPopoverOfContentWidthStaysInTheFrame(t *testing.T) {
	long := strings.Repeat("Extract ", 20)
	p := Popover{ID: "pop", Rows: []ListRow{{ID: "a", Title: long}}}
	c := layout.Compose(p.Layout(), 40, 10)
	if r := c.Rects["pop"]; r.X < 0 || r.X+r.W > 40 || !strings.Contains(stripANSI(c.Frame), "…") {
		t.Fatalf("popover %+v:\n%s", r, stripANSI(c.Frame))
	}
	if r := layout.LayoutScene(p.Layout(), 300, 200, proportional()).Rects["pop"]; r.X < 0 || r.X+r.W > 300 {
		t.Fatalf("window popover %+v", r)
	}
}

// ListRows holds the list that many rows tall however few rows it has,
// so a preview under it stays put as the results change.
func TestPopoverListRowsHoldsItsHeight(t *testing.T) {
	preview := layout.Label{NodeBase: layout.NodeBase{ID: "pv"}, Text: "package main"}
	pop := func(n int) layout.Node {
		return Popover{ID: "pop", Width: layout.Fixed(30), Rows: completionRows()[:n], ListRows: 4, Preview: preview}.Layout()
	}
	empty := Popover{ID: "pop", Width: layout.Fixed(30), Empty: "No results", ListRows: 4, Preview: preview}.Layout()
	want := layout.Compose(pop(4), 60, 20).Rects["pv"].Y
	for _, n := range []layout.Node{pop(1), pop(3), empty} {
		if got := layout.Compose(n, 60, 20).Rects["pv"].Y; got != want {
			t.Fatalf("terminal: preview at %d, %d with four rows", got, want)
		}
	}
	wantP := layout.LayoutScene(pop(4), 600, 400, points).Rects["pv"].Y
	for _, n := range []layout.Node{pop(1), empty} {
		if got := layout.LayoutScene(n, 600, 400, points).Rects["pv"].Y; got != wantP {
			t.Fatalf("window: preview at %v, %v with four rows", got, wantP)
		}
	}
}

// A header line stands over the fields, the fields over the list past a
// hairline, and the preview under the list past another, edge to edge.
func TestPopoverHeaderChildrenAndPreview(t *testing.T) {
	head := []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "mode"}, Text: "Text"}, layout.NewSpacer(), layout.Label{NodeBase: layout.NodeBase{ID: "status"}, Text: "5 results"}}
	field := layout.Input{NodeBase: layout.NodeBase{ID: "q", W: layout.Grow(1)}, Value: "handler"}
	preview := layout.Label{NodeBase: layout.NodeBase{ID: "pv", W: layout.Grow(1)}, Text: "package main"}
	p := Popover{ID: "pop", Width: layout.Fixed(40), Header: head, Children: []layout.Node{field}, Rows: completionRows(), ListRows: 6, Preview: preview}
	c := layout.Compose(p.Layout(), 60, 30)
	lines := strings.Split(stripANSI(c.Frame), "\n")
	mode, status, q, a, d, pv, pop := c.Rects["mode"], c.Rects["status"], c.Rects["q"], c.Rects["a"], c.Rects["d"], c.Rects["pv"], c.Rects["pop"]
	if mode.Y != pop.Y+1 || status.Y != mode.Y || status.X+status.W != pop.X+pop.W-2 || q.Y <= mode.Y {
		t.Fatalf("header %+v %+v, field %+v in %+v", mode, status, q, pop)
	}
	if a.Y != q.Y+2 || !strings.Contains(lines[q.Y+1], "────") {
		t.Fatalf("no hairline between the field %+v and the list %+v:\n%s", q, a, strings.Join(lines, "\n"))
	}
	if pv.Y != d.Y+2+2 || !strings.Contains(lines[pv.Y-1], "────") || pv.X != pop.X+1 || pv.W != pop.W-2 {
		t.Fatalf("preview %+v under %+v in %+v:\n%s", pv, d, pop, strings.Join(lines, "\n"))
	}
	s := layout.LayoutScene(p.Layout(), 600, 400, points)
	var rules []layout.PointRect
	for _, op := range s.Ops {
		if b, ok := op.(layout.BoxOp); ok && b.Box.Fill == layout.FillPressed && b.Rect.H <= 1 {
			rules = append(rules, b.Rect)
		}
	}
	sp := s.Rects["pop"]
	if len(rules) != 2 || rules[0].Y >= s.Rects["a"].Y || rules[1].Y >= s.Rects["pv"].Y || rules[1].W < sp.W-2*points.Border {
		t.Fatalf("window rules %+v in %+v", rules, sp)
	}
}

// A popover Beside another sits on its right, level with its top, as
// tall as its content.
func TestPopoverBesideAnother(t *testing.T) {
	root := layout.Col{Children: []layout.Node{
		layout.Row{NodeBase: layout.NodeBase{ID: "at", H: layout.Fixed(1)}, Children: []layout.Node{layout.Label{Text: "x"}}},
		Popover{ID: "list", Anchor: "at", Width: layout.Fixed(20), Rows: completionRows()}.Layout(),
		Popover{ID: "doc", Anchor: "list", Beside: true, Width: layout.Fixed(16), Footer: "Print prints."}.Layout(),
	}}
	c := layout.Compose(root, 80, 24)
	list, doc := c.Rects["list"], c.Rects["doc"]
	if doc.X != list.X+list.W || doc.Y != list.Y || doc.W != 16 || doc.H >= list.H {
		t.Fatalf("doc %+v beside list %+v", doc, list)
	}
}

// A popover Over its anchor grows out of it: centered on it, level with
// its top, its bare field a control tall with the search icon in the
// rows' icon column, the query's text after it.
func TestPopoverOverItsFieldWithIcon(t *testing.T) {
	field := layout.Input{NodeBase: layout.NodeBase{ID: "q", W: layout.Grow(1)}, Focused: true}
	root := layout.Col{Children: []layout.Node{
		layout.Col{NodeBase: layout.NodeBase{H: layout.Points(20)}},
		layout.Row{Children: []layout.Node{layout.NewSpacer(), layout.Col{NodeBase: layout.NodeBase{ID: "title", W: layout.Points(200), H: layout.ControlSize()}}, layout.NewSpacer()}},
		layout.Col{NodeBase: layout.NodeBase{H: layout.Grow(1)}},
		Popover{ID: "pop", Anchor: "title", Over: true, FieldIcon: layout.IconSearch, Width: layout.Points(400), Field: field,
			Rows: []ListRow{{ID: "r0", Icon: layout.IconFile, Title: "main.go"}}}.Layout(),
	}}
	s := layout.LayoutScene(root, 800, 500, points)
	a, p, q := s.Rects["title"], s.Rects["pop"], s.Rects["q"]
	if p.X+p.W/2 != a.X+a.W/2 || p.Y > a.Y || a.Y-p.Y > points.Border {
		t.Errorf("popover %+v over the field %+v", p, a)
	}
	var icon, rowIcon layout.PointRect
	for _, op := range s.Ops {
		if o, ok := op.(layout.IconOp); ok {
			switch o.Name {
			case layout.IconSearch:
				icon = o.Rect
			case layout.IconFile:
				rowIcon = o.Rect
			}
		}
	}
	if icon.W == 0 || icon.X != rowIcon.X || q.X < icon.X+icon.W {
		t.Errorf("search icon %+v, row icon %+v, query %+v", icon, rowIcon, q)
	}
	if math.Abs((q.Y+q.H/2)-(a.Y+a.H/2)) > points.Border {
		t.Errorf("the query %+v is not where the field %+v was", q, a)
	}
}

// Inset sets Children where the rows' text starts, a step in from the
// panel's sides (a cell in a terminal); a Scroll keeps its bar at the
// edge, its content inset instead, and a rule still spans the panel.
func TestPopoverInsetChildren(t *testing.T) {
	note := "Fixes the parser."
	p := Popover{ID: "pop", Width: layout.Fixed(30), Inset: true, Rows: completionRows(), Children: []layout.Node{
		layout.Label{NodeBase: layout.NodeBase{ID: "head"}, Text: "abc123  Ada"},
		layout.Rule{Hairline: true},
		layout.Scroll{NodeBase: layout.NodeBase{ID: "sc", W: layout.Grow(1)}, Child: layout.Label{NodeBase: layout.NodeBase{ID: "body"}, Text: note, Wrap: true}},
	}}
	s := layout.LayoutScene(p.Layout(), 600, 400, points)
	var row layout.TextOp
	for _, op := range s.Ops {
		if op, ok := op.(layout.TextOp); ok && op.Text == "Print" {
			row = op
		}
	}
	pop, head, body, sc := s.Rects["pop"], s.Rects["head"], s.Rects["body"], s.Rects["sc"]
	if head.X != row.Rect.X || body.X != row.Rect.X {
		t.Errorf("children at x %v and %v, a row's text at %v", head.X, body.X, row.Rect.X)
	}
	if right := pop.X + pop.W - (head.X + head.W); right != head.X-pop.X {
		t.Errorf("child %+v not inset alike on both sides of %+v", head, pop)
	}
	if sc.X != pop.X+points.Border || sc.W != pop.W-2*points.Border {
		t.Errorf("scroll %+v not edge to edge in %+v", sc, pop)
	}
	c := layout.Compose(p.Layout(), 60, 20)
	if cp, ch := c.Rects["pop"], c.Rects["head"]; ch.X != cp.X+2 || ch.W != cp.W-4 {
		t.Errorf("terminal child %+v in popover %+v", ch, cp)
	}
	// Without it they stay edge to edge.
	p.Inset = false
	if h := layout.LayoutScene(p.Layout(), 600, 400, points).Rects["head"]; h.X != pop.X+points.Border {
		t.Errorf("edge-to-edge child at %+v", h)
	}
}

// A path's detail cut short keeps its end: the folder it names.
func TestListRowDetailKeepEndCutsInTheMiddle(t *testing.T) {
	path := "~/Projects/lunguini/penne"
	row := ListRow{ID: "w", Title: "penne", Detail: path, DetailKeepEnd: len("/penne")}
	c := layout.Compose(Popover{ID: "pop", Width: layout.Fixed(22), Rows: []ListRow{row}}.Layout(), 60, 5)
	frame := stripANSI(c.Frame)
	if !strings.Contains(frame, "…/penne") {
		t.Fatalf("the detail's end was not kept:\n%s", frame)
	}
	row.DetailKeepEnd = 0
	c = layout.Compose(Popover{ID: "pop", Width: layout.Fixed(22), Rows: []ListRow{row}}.Layout(), 60, 5)
	if strings.Contains(stripANSI(c.Frame), "/penne") {
		t.Fatalf("without DetailKeepEnd the detail kept its end:\n%s", stripANSI(c.Frame))
	}
}

// A popover's rows are a menu's height at every density, roomier than a
// list's, and its list stands the density's inset in from the panel; a
// click and a hover anywhere on a row land on it. A Tight one (a
// completion list) keeps a list's rows.
func TestPopoverRowsTakeTheMenuMetricsOfTheDensity(t *testing.T) {
	rows := []ListRow{{ID: "a", Title: "main.go", Group: "Files"}, {ID: "b", Title: "notes.md", Group: "Files"}}
	for _, d := range []theme.Density{theme.Compact, theme.Regular, theme.Comfortable} {
		sz := theme.Default().With(theme.Seeds{Density: d}).Size
		m := points
		m.Sizes = sz
		s := layout.LayoutScene(Popover{ID: "pop", Width: layout.Points(300), Rows: rows}.Layout(), 600, 400, m)
		a, b, pop := s.Rects["a"], s.Rects["b"], s.Rects["pop"]
		if a.H != sz.MenuRow || b.H != sz.MenuRow || sz.MenuRow <= sz.Row {
			t.Errorf("density %d: rows %v and %v tall, want the menu's %v (a list's %v)", d, a.H, b.H, sz.MenuRow, sz.Row)
		}
		if in := a.X - pop.X - m.Border; in != sz.MenuInset {
			t.Errorf("density %d: the list stands %v in, want %v", d, in, sz.MenuInset)
		}
		if b.Y != a.Y+a.H {
			t.Errorf("density %d: rows %+v and %+v do not follow on", d, a, b)
		}
		for _, y := range []float64{b.Y + 1, b.Y + b.H/2, b.Y + b.H - 1} {
			if id, _ := s.HitTest(b.X+b.W/2, y); id != "b" {
				t.Errorf("density %d: a click at %v of row b (%+v) hits %q", d, y, b, id)
			}
		}
		tight := layout.LayoutScene(Popover{ID: "pop", Width: layout.Points(300), Rows: rows, Tight: true}.Layout(), 600, 400, m)
		if h := tight.Rects["a"].H; h != sz.Row {
			t.Errorf("density %d: a tight popover's row is %v tall, want a list's %v", d, h, sz.Row)
		}
	}
	// A terminal keeps a row a line and the rows against the border.
	c := layout.Compose(Popover{ID: "pop", Width: layout.Fixed(30), Rows: rows}.Layout(), 60, 20)
	if a, pop := c.Rects["a"], c.Rects["pop"]; a.H != 1 || a.X != pop.X+1 {
		t.Errorf("terminal row %+v in %+v", a, pop)
	}
}

// Menu sets a row in a popover's Children at the menu's height too.
func TestListRowMenuHeight(t *testing.T) {
	m := points
	m.Sizes = theme.Default().Size
	s := layout.LayoutScene(layout.Col{Children: []layout.Node{ListRow{ID: "list", Title: "a"}.Layout(), ListRow{ID: "menu", Title: "b", Menu: true}.Layout()}}, 300, 200, m)
	if l, mn := s.Rects["list"].H, s.Rects["menu"].H; l != m.Sizes.Row || mn != m.Sizes.MenuRow {
		t.Fatalf("list row %v, menu row %v", l, mn)
	}
}
