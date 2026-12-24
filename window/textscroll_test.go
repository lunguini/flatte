package window

import (
	"strings"
	"testing"
	"time"

	"github.com/lunguini/flatte/flatui/layout"
)

func TestTextScrollOffset(t *testing.T) {
	start := time.Unix(1000, 0)
	op := layout.TextOp{Text: "long", Truncate: true, Rect: layout.PointRect{W: 10, H: 5}}
	s := textScroll{text: "long", rect: op.Rect, since: start}
	for _, tc := range []struct {
		after time.Duration
		want  float64
		more  bool
	}{
		{0, 0, true},
		{scrollRest, 0, true},
		{scrollRest + time.Second, scrollSpeed, true},
		{scrollRest + time.Minute, 90, false}, // at its end, it stays
	} {
		if x, more := s.offset(op, 90, start.Add(tc.after)); x != tc.want || more != tc.more {
			t.Errorf("after %v: %v %v, want %v %v", tc.after, x, more, tc.want, tc.more)
		}
	}
	later := start.Add(time.Minute)
	other := op
	other.Rect.Y = 7
	for name, o := range map[string]layout.TextOp{"another place": other, "another text": {Text: "x", Truncate: true, Rect: op.Rect}, "not truncated": {Text: "long", Rect: op.Rect}} {
		if x, more := s.offset(o, 90, later); x != 0 || more {
			t.Errorf("%s scrolls: %v %v", name, x, more)
		}
	}
	if x, more := s.offset(op, 0, later); x != 0 || more {
		t.Errorf("text that fits scrolls: %v %v", x, more)
	}
}

func TestHoverScrollsCutOffText(t *testing.T) {
	st := controlsState()
	h, _ := newTestHost(t, st)
	now := time.Unix(1000, 0)
	h.clock = func() time.Time { return now }
	h.start(400, 300)
	h.render()
	long := strings.Repeat("word ", 40)
	rect := layout.PointRect{X: 10, Y: 10, W: 60, H: 20}
	fits := layout.PointRect{X: 10, Y: 40, W: 60, H: 20}
	s := h.surface
	s.scene.Ops = []layout.Op{
		layout.TextOp{Text: long, Truncate: true, Rect: rect, Clip: rect},
		layout.TextOp{Text: "a", Truncate: true, Rect: fits, Clip: fits},
	}
	if tip, changed := s.scrollAt(20, 15, "Row"); tip != long+"\nRow" || !changed || s.pres.scroll.text != long {
		t.Fatalf("over cut-off text: tip %q changed %v scroll %+v", tip, changed, s.pres.scroll)
	}
	since := s.pres.scroll.since
	now = now.Add(time.Second)
	if _, changed := s.scrollAt(30, 15, ""); changed || s.pres.scroll.since != since {
		t.Error("moving within it starts over")
	}
	if tip, _ := s.scrollAt(30, 15, "About "+long); tip != "About "+long {
		t.Errorf("the text twice: %q", tip)
	}
	if tip, changed := s.scrollAt(12, 45, ""); tip != "" || !changed || s.pres.scroll.text != "" {
		t.Errorf("over text that fits: %q %v %+v", tip, changed, s.pres.scroll)
	}
	s.scrollAt(20, 15, "")
	if _, changed := s.scrollAt(-1, -1, ""); !changed || s.pres.scroll.text != "" {
		t.Error("leaving the view does not stop it")
	}
	// A layer over it takes the pointer.
	s.scene.Ops = append(s.scene.Ops, layout.LayerOp{Rect: rect})
	if tip, _ := s.scrollAt(20, 15, ""); tip != "" {
		t.Errorf("through an overlay: %q", tip)
	}
}

// A name set to be shown whole is, as soon as the pointer is on it and over
// its own place; not one that fits, nor once it moved from under the pointer.
func TestCutOffNameIsShownWholeAtOnce(t *testing.T) {
	h, _ := newTestHost(t, controlsState())
	now := time.Unix(1000, 0)
	h.clock = func() time.Time { return now }
	h.start(400, 300)
	h.render()
	s := h.surface
	rect := layout.PointRect{X: 40, Y: 60, W: 50, H: 20}
	name := layout.TextOp{Text: "InvoiceTableHeader.vue", Truncate: true, ShowWhole: true, Rect: rect, Clip: rect}
	below := name
	below.Rect.Y, below.Clip.Y = 80, 80
	s.scene.Ops = []layout.Op{name, below}
	h.hover(50, 70)
	p := h.presentation()
	if p.tip != name.Text || p.tipWait != 0 || s.pres.scroll.text != "" {
		t.Fatalf("tip %q, wait %v, scrolling %q", p.tip, p.tipWait, s.pres.scroll.text)
	}
	op, ok := tipText(s.withTip(s.scene, p), len(s.scene.Ops))
	if !ok || op.Text != name.Text || op.Rect.X != rect.X || op.Rect.Y >= rect.Y+rect.H || op.Rect.Y+op.Rect.H <= rect.Y {
		t.Errorf("shown at %+v, want over %+v", op.Rect, rect)
	}
	h.hover(50, 90) // the same name on the next row
	if p = h.presentation(); p.tipWhole.Rect != below.Rect {
		t.Errorf("the next row shows %+v", p.tipWhole.Rect)
	}
	s.scene.Ops = s.scene.Ops[:1] // scrolled away
	if p = h.presentation(); p.tip != "" {
		t.Errorf("still shows %q", p.tip)
	}
	name.Text = "a"
	s.scene.Ops = []layout.Op{name}
	h.hover(50, 70)
	if p = h.presentation(); p.tip != "" {
		t.Errorf("a name that fits shows %q", p.tip)
	}
}
