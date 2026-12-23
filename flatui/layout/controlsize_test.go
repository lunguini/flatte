package layout

import (
	"math"
	"testing"
)

func TestPointControlsShareMinimumHeight(t *testing.T) {
	m := testMetrics
	m.DefaultPadding = true
	m.ControlHeight = 32
	s := LayoutScene(Col{Align: AlignStart, Children: []Node{
		Button{NodeBase: NodeBase{ID: "button"}, Label: "OK"},
		Toggle{NodeBase: NodeBase{ID: "toggle"}, Label: "On"},
		Input{NodeBase: NodeBase{ID: "input"}, Value: "abc"},
		Button{NodeBase: NodeBase{ID: "icon"}, Icon: IconSearch, Label: "search"},
		Input{NodeBase: NodeBase{ID: "bare"}, Bare: true},
		Input{NodeBase: NodeBase{ID: "area", H: Points(70)}, Multiline: true},
		Button{NodeBase: NodeBase{ID: "fixed", H: Points(12)}, Label: "small"},
		Input{NodeBase: NodeBase{ID: "zero", H: Fixed(0)}},
	}}, 200, 400, m)
	for _, id := range []string{"button", "input", "icon"} {
		if got := s.Rects[id].H; got != 32 {
			t.Errorf("%s height %v", id, got)
		}
	}
	// A toggle is boxless: as tall as its indicator or its line, no more.
	if got := s.Rects["toggle"].H; got != 16 /* the line's; the 14pt check is shorter */ {
		t.Errorf("toggle height %v, want its line's", got)
	}
	if r := s.Rects["icon"]; r.W != r.H {
		t.Errorf("auto icon not square: %v", r)
	}
	if s.Rects["bare"].H != 16 || s.Rects["area"].H != 70 || s.Rects["fixed"].H != 12 || s.Rects["zero"].H != 0 {
		t.Fatalf("explicit/bare geometry changed: %v", s.Rects)
	}
}

func TestPointControlHeightGrowsForFontAndAcceptsOverride(t *testing.T) {
	m := testMetrics
	m.DefaultPadding = true
	m.ControlHeight = 40
	m.MeasureText = func(_ string, style TextStyle, _ float64) (float64, float64) {
		if style.Size > 30 {
			return 20, 64
		}
		return 20, 16
	}
	s := LayoutScene(Col{Align: AlignStart, Children: []Node{
		Button{NodeBase: NodeBase{ID: "normal"}, Label: "OK"},
		Button{NodeBase: NodeBase{ID: "large"}, Label: "OK", Style: TextStyle{Size: 40}},
		Input{NodeBase: NodeBase{ID: "field"}, Style: TextStyle{Size: 40}},
		Toggle{NodeBase: NodeBase{ID: "toggle"}, Label: "On", Style: TextStyle{Size: 40}},
	}}, 200, 400, m)
	if s.Rects["normal"].H != 40 {
		t.Fatalf("theme minimum ignored: %v", s.Rects["normal"])
	}
	for _, id := range []string{"large", "field"} {
		if s.Rects[id].H != 72 {
			t.Errorf("%s clips larger text: %v", id, s.Rects[id])
		}
	}
	if s.Rects["toggle"].H != 64 {
		t.Errorf("toggle clips larger text: %v", s.Rects["toggle"])
	}
}

func TestInvalidPointControlMinimumDoesNotPoisonGeometry(t *testing.T) {
	for _, minimum := range []float64{-1, math.NaN(), math.Inf(1)} {
		m := testMetrics
		m.DefaultPadding = true
		m.ControlHeight = minimum
		r := LayoutScene(Col{Align: AlignStart, Children: []Node{Button{NodeBase: NodeBase{ID: "b"}, Label: "OK"}}}, 200, 100, m).Rects["b"]
		if math.IsNaN(r.H) || math.IsInf(r.H, 0) || r.H != 24 {
			t.Fatalf("minimum %v rect %v", minimum, r)
		}
	}
}

// A design system's density sets the default insets: controls, item rows
// and decorated panels take Metrics.Insets; zero fields keep the built-in
// 4×8 and 12pt.
func TestPointDefaultInsetsFollowMetrics(t *testing.T) {
	tree := func() Node {
		return Col{Align: AlignStart, Children: []Node{
			Button{NodeBase: NodeBase{ID: "button"}, Label: "OK"},
			Row{NodeBase: NodeBase{ID: "item", ItemPadding: true}, Children: []Node{Label{NodeBase: NodeBase{ID: "itemText"}, Text: "a"}}},
			Col{NodeBase: NodeBase{ID: "panel", Box: Box{Border: BorderRounded}}, Children: []Node{Label{NodeBase: NodeBase{ID: "panelText"}, Text: "b"}}},
		}}
	}
	for _, tc := range []struct {
		in         Insets
		v, h, pane float64
	}{
		{Insets{}, 4, 8, 12},
		{Insets{Vertical: 3, Horizontal: 6, Panel: 10}, 3, 6, 10},
		{Insets{Horizontal: 10}, 4, 10, 12},
	} {
		m := testMetrics
		m.DefaultPadding = true
		m.Insets = tc.in
		s := LayoutScene(tree(), 300, 400, m)
		b, txt := s.Rects["item"], s.Rects["itemText"]
		if txt.X-b.X != tc.h || txt.Y-b.Y != tc.v {
			t.Errorf("%+v: item inset %v,%v, want %v,%v", tc.in, txt.X-b.X, txt.Y-b.Y, tc.h, tc.v)
		}
		p, pt := s.Rects["panel"], s.Rects["panelText"]
		if pt.X-p.X != tc.pane+m.Border || pt.Y-p.Y != tc.pane+m.Border {
			t.Errorf("%+v: panel inset %v,%v, want %v", tc.in, pt.X-p.X, pt.Y-p.Y, tc.pane)
		}
		if bw := s.Rects["button"].W - 2*tc.h; bw != 12 { // "OK" in testMetrics
			t.Errorf("%+v: button width %v", tc.in, bw)
		}
	}
}

// The spacing rules in points: a toggle has no side inset and its label
// is a step after its indicator; a text area's lines stand the room a
// single line has in a control, at the control's side inset.
func TestPointSpacingRules(t *testing.T) {
	m := testMetrics
	m.DefaultPadding = true
	m.ControlHeight = 34
	m.Step = 8
	// The glyphs are theme.Sizes tokens: a theme that changes them moves
	// the layout with it.
	m.Sizes.Check, m.Sizes.SwitchWidth, m.Sizes.SwitchHeight = 15, 30, 21
	m.Insets = Insets{Vertical: 4, Horizontal: 12, Panel: 12}
	m.MeasureText = func(s string, _ TextStyle, _ float64) (float64, float64) { return float64(len(s)) * 7, 19 }
	s := LayoutScene(Col{Align: AlignStart, Children: []Node{
		Toggle{NodeBase: NodeBase{ID: "box"}, Label: "On"},
		Toggle{NodeBase: NodeBase{ID: "switch"}, Kind: ToggleSwitch, Label: "On"},
		Toggle{NodeBase: NodeBase{ID: "bare"}, Kind: ToggleSwitch},
		Input{NodeBase: NodeBase{ID: "area", H: Points(80)}, Multiline: true, Value: "a"},
	}}, 300, 400, m)
	for id, want := range map[string]PointRect{
		"box":    {W: 15 + 8 + 14, H: 19},
		"switch": {W: 30 + 8 + 14, H: 21},
		"bare":   {W: 30, H: 21},
	} {
		if got := s.Rects[id]; got.W != want.W || got.H != want.H {
			t.Errorf("%s %vx%v, want %vx%v", id, got.W, got.H, want.W, want.H)
		}
	}
	area := s.Rects["area"]
	for _, op := range s.Ops {
		if in, ok := op.(InputOp); ok && in.ID == "area" {
			if top, left := in.Rect.Y-area.Y, in.Rect.X-area.X; top != (34-19)/2.0 || left != 12 {
				t.Errorf("text area content at %v,%v from its box, want 12,7.5", left, top)
			}
		}
	}
}

// A box that bleeds keeps its node's ink on the node's edges: a quiet
// button's label starts at its rect, its bezel and pointer area reach the
// inset past it on either side; a plain box draws past its rect the same
// way. A terminal ignores it.
func TestBoxBleed(t *testing.T) {
	m := testMetrics
	m.DefaultPadding = true
	m.ControlHeight = 34
	m.Insets = Insets{Vertical: 4, Horizontal: 12, Panel: 12}
	m.MeasureText = func(s string, _ TextStyle, _ float64) (float64, float64) { return float64(len(s)) * 7, 19 }
	quiet := Button{NodeBase: NodeBase{ID: "q", Box: Box{Bleed: ControlInsetSize()}}, Label: "Later", Plain: true}
	box := Row{NodeBase: NodeBase{ID: "a", W: Points(10), H: Points(16), NoPadding: true, Box: Box{Round: true, Interactive: true, Bleed: Points(3)}}}
	s := LayoutScene(Row{NodeBase: NodeBase{PadLeft: 4}, Align: AlignStart, Children: []Node{quiet, box}}, 300, 100, m)
	q, a := s.Rects["q"], s.Rects["a"]
	if q.W != 35 {
		t.Errorf("quiet button %v wide, want its label's 35 (no side inset)", q.W)
	}
	for _, op := range s.Ops {
		switch o := op.(type) {
		case ControlOp:
			if o.ID == "q" && (o.Rect.X != q.X-12 || o.Rect.W != q.W+24 || o.Content.X != q.X) {
				t.Errorf("quiet bezel %+v content %+v, want 12 past %+v with the label on its edge", o.Rect, o.Content, q)
			}
		case BoxOp:
			if o.ID == "a" && (o.Rect.X != a.X-3 || o.Rect.W != a.W+6) {
				t.Errorf("box drawn at %+v, want 3 past %+v", o.Rect, a)
			}
		}
	}
	if id, _ := s.HitTest(q.X-6, q.Y+q.H/2); id != "q" {
		t.Errorf("the bleed takes the pointer for %q, want q", id)
	}
	if _, rects := SolveAndCompose(Row{Children: []Node{quiet}}, 20, 1); rects["q"].W != 7 {
		t.Errorf("terminal quiet button %+v, want its spaced label", rects["q"])
	}
}
