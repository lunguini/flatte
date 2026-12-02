package kit

import (
	"strings"
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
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
	if q, pop := c.Rects["q"], c.Rects["pop"]; q.X != pop.X+2 || q.W != pop.W-4 {
		t.Errorf("terminal field %+v in %+v", q, pop)
	}
	s := layout.LayoutScene(p.Layout(), 600, 400, points)
	if q, pop := s.Rects["q"], s.Rects["pop"]; q.X-pop.X > points.Border || q.W < pop.W-2*points.Border || q.Y-pop.Y > 4 {
		t.Errorf("window field %+v in %+v", q, pop)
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
	if later <= first-menuInset {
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
