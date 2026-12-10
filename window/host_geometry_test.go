package window

import (
	"context"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui"
	"github.com/lunguini/flatte/flatui/layout"
)

func TestHostListAdoptUsesMeasuredPointRows(t *testing.T) {
	var list flatui.List
	list.SetCount(20)
	s := &testState{}
	s.root = func(*testState) layout.Node {
		rows := list.Rows("songs", func(int, bool) layout.Node {
			return layout.Label{NodeBase: layout.NodeBase{H: layout.Points(30)}, Text: "song"}
		})
		rows.ID = "songs"
		rows.W, rows.H = layout.Grow(1), layout.Grow(1)
		return rows
	}
	app := testApp(s)
	original := app.Handle
	app.Handle = func(state *testState, event flatte.Event, fx flatte.Effects[testState]) {
		original(state, event, fx)
		if e, ok := event.(flatte.LayoutEvent); ok {
			list.Adopt(e, "songs")
		}
	}
	b := &fakeBackend{}
	h := newHost(context.Background(), app, cellMetrics, b.post, func() {}, func() {})
	t.Cleanup(h.cancel)
	h.start(160, 100)
	h.render()
	if list.Height() != 3 {
		t.Fatalf("native list height %d, rounded cells would incorrectly give 6", list.Height())
	}
	if r := h.scene.Rects["songs:0"]; r.H != 30 {
		t.Fatalf("row geometry %v", r)
	}
	h.render()
	before := s.layouts
	h.resize(160, 100.5)
	h.render()
	if s.layouts != before+1 {
		t.Fatalf("fractional resize layouts %d want %d", s.layouts, before+1)
	}
	event := s.events[len(s.events)-1].(flatte.LayoutEvent)
	if event.PointRects["songs"].H != 100.5 || event.Rects["songs"].H != 6 {
		t.Fatalf("native/cell geometry %+v / %+v", event.PointRects["songs"], event.Rects["songs"])
	}
	if event.Line != cellMetrics.Line || event.Line <= 0 {
		t.Fatalf("line %v, want the metrics' %v", event.Line, cellMetrics.Line)
	}
}

type corruptLayoutTracer struct {
	flatte.NoopTracer
	layouts int
}

func (tr *corruptLayoutTracer) Event(event flatte.Event) {
	if e, ok := event.(flatte.LayoutEvent); ok {
		tr.layouts++
		e.Rects["viewport"] = layout.Rect{H: -1}
		e.PointRects["viewport"] = layout.PointRect{H: -1}
	}
}

func TestHostLayoutGeometryMapsAreOwnedByRecipient(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node {
		return layout.Col{NodeBase: layout.NodeBase{ID: "viewport", H: layout.Grow(1)}}
	}}
	app := testApp(s)
	tr := &corruptLayoutTracer{}
	app.Tracer = tr
	received := 0
	app.Handle = func(_ *testState, event flatte.Event, _ flatte.Effects[testState]) {
		if e, ok := event.(flatte.LayoutEvent); ok {
			received++
			if e.Rects["viewport"].H != 6 || e.PointRects["viewport"].H != 100 {
				t.Fatalf("tracer mutated handler geometry %+v", e)
			}
			e.Rects["viewport"] = layout.Rect{H: -2}
			e.PointRects["viewport"] = layout.PointRect{H: -2}
		}
	}
	b := &fakeBackend{}
	h := newHost(context.Background(), app, cellMetrics, b.post, func() {}, func() {})
	t.Cleanup(h.cancel)
	h.start(160, 100)
	h.render()
	h.render()
	if received != 1 || tr.layouts != 1 {
		t.Fatalf("recipient mutation changed settling: handler %d tracer %d", received, tr.layouts)
	}
	if h.scene.Rects["viewport"].H != 100 {
		t.Fatal("recipient changed native scene geometry")
	}
}

// The frame's size comes with every LayoutEvent, so an app need not give its
// root an ID to learn it, and a resize that moves no ID'd rect still arrives.
func TestHostLayoutEventCarriesTheFrameSize(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "top"}, Text: "x"}}}
	}}
	h, _ := newTestHost(t, s)
	h.start(160, 64)
	h.render()
	last := func() flatte.LayoutEvent {
		for i := len(s.events) - 1; i >= 0; i-- {
			if e, ok := s.events[i].(flatte.LayoutEvent); ok {
				return e
			}
		}
		t.Fatal("no LayoutEvent")
		return flatte.LayoutEvent{}
	}
	if e := last(); e.Frame != (layout.Rect{W: 20, H: 4}) || e.FramePoints != (layout.PointRect{W: 160, H: 64}) {
		t.Fatalf("frame %+v / %+v", e.Frame, e.FramePoints)
	}
	h.resize(200, 80)
	h.render()
	if e := last(); e.Frame != (layout.Rect{W: 25, H: 5}) || e.FramePoints != (layout.PointRect{W: 200, H: 80}) {
		t.Fatalf("after a resize that moves no rect: frame %+v / %+v", e.Frame, e.FramePoints)
	}
}

// A frame root with an ID (to read the size, say) covers every point, so it
// must not make the title strip count as an app's control: only a node smaller
// than the frame takes the press away from the window.
func TestHostBareIgnoresAFrameFillingRoot(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node {
		return layout.Col{NodeBase: layout.NodeBase{ID: "frame"}, Children: []layout.Node{
			layout.Label{NodeBase: layout.NodeBase{ID: "tab"}, Text: "tab"},
		}}
	}}
	h, _ := newTestHost(t, s)
	h.start(160, 64)
	r := h.fresh().Rects["tab"]
	if got := h.hit(150, 60); got != "frame" {
		t.Fatalf("hit on the backdrop = %q, want the root", got)
	}
	if !h.bare(150, 60) {
		t.Error("the root's backdrop is not bare")
	}
	if h.bare(r.X+1, r.Y+1) {
		t.Error("a press on a tab is bare")
	}
}
