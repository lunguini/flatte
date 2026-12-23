package window

import (
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// brokenNode panics when the scene lays it out.
type brokenNode struct{ layout.NodeBase }

func (brokenNode) Render(layout.Rect) string { panic("broken node") }

// A panic laying out a frame goes to App.Panic once, as "Layout", and the
// window keeps its last scene; once a frame lays out cleanly again, the
// next failure reports again.
func TestLayoutPanicReachesAppPanic(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node { return layout.Text{String: "fine"} }}
	app := testApp(s)
	var got []flatte.Panic
	app.Panic = func(_ *testState, p flatte.Panic, _ flatte.Effects[testState]) { got = append(got, p) }
	h, b := newTestHostWithApp(t, app)
	h.start(80, 48)
	good := h.render()
	broken := func(*testState) layout.Node { return brokenNode{} }
	s.root = broken
	for range 3 {
		h.dirty = true
		if scene := h.render(); len(scene.Ops) != len(good.Ops) {
			t.Fatalf("a failed layout showed %+v, want the last scene", scene.Ops)
		}
	}
	b.drain(t, 1)
	if len(got) != 1 || got[0].In != "Layout" || got[0].Value != "broken node" || len(got[0].Stack) == 0 {
		t.Fatalf("panics = %+v, want one from Layout", got)
	}
	s.root = func(*testState) layout.Node { return layout.Text{String: "fine"} }
	h.dirty = true
	h.render()
	s.root = broken
	h.dirty = true
	h.render()
	b.drain(t, 1)
	if len(got) != 2 {
		t.Fatalf("after a clean frame the next failure reported %d times in all, want 2", len(got))
	}
}

// Without App.Panic a panic laying out a frame goes on, as before.
func TestLayoutPanicWithoutAppPanic(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node { return brokenNode{} }}
	h, _ := newTestHost(t, s)
	h.start(80, 48)
	defer func() {
		if recover() == nil {
			t.Fatal("the panic was swallowed")
		}
	}()
	h.render()
}
