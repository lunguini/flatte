package window

import (
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// panickyUI is a ui whose frame queries panic.
type panickyUI struct {
	ui
	cursor, title bool
}

func (u panickyUI) frameCursor() *flatte.Cursor {
	if u.cursor {
		panic("cursor query")
	}
	return nil
}

func (u panickyUI) frameTitle() string {
	if u.title {
		panic("title query")
	}
	return u.ui.frameTitle()
}

func panicHost(t *testing.T) (*host, *fakeBackend, *[]flatte.Panic) {
	t.Helper()
	s := &testState{root: func(*testState) layout.Node { return layout.Text{String: "fine"} }}
	app := testApp(s)
	var got []flatte.Panic
	app.Panic = func(_ *testState, p flatte.Panic, _ flatte.Effects[testState]) { got = append(got, p) }
	h, b := newTestHostWithApp(t, app)
	h.start(80, 48)
	return h, b, &got
}

// A panic finding what to repaint goes to App.Panic as "Draw", and the
// frame repaints in full instead.
func TestDamagePanicIsReportedAndRepaintsAll(t *testing.T) {
	h, b, got := panicHost(t)
	defer func(f func(*drawnFrame, layout.Scene, presentation, float64, float64, float64, string) ([]layout.PointRect, bool)) {
		damageOf = f
	}(damageOf)
	damageOf = func(*drawnFrame, layout.Scene, presentation, float64, float64, float64, string) ([]layout.PointRect, bool) {
		panic("damage")
	}
	st := &windowState{ui: h.surface}
	rects, full := st.damage(h.render(), presentation{}, CGSize{Width: 80, Height: 48}, 1)
	if !full || rects != nil {
		t.Errorf("damage = %v, %v after a panic, want a full repaint", rects, full)
	}
	b.drain(t, 1)
	if len(*got) != 1 || (*got)[0].In != "Draw" || (*got)[0].Value != "damage" {
		t.Fatalf("panics = %+v, want one from Draw", *got)
	}
}

// A panic placing the carets or applying what the frame asks of the window
// goes to App.Panic as "Draw"; the frame is still recorded as drawn and the
// rest runs.
func TestPanicAfterPaintIsReportedAndTheWindowGoesOn(t *testing.T) {
	for name, u := range map[string]panickyUI{"carets": {cursor: true}, "title": {title: true}} {
		t.Run(name, func(t *testing.T) {
			h, b, got := panicHost(t)
			u.ui = h.surface
			st := &windowState{ui: u}
			f := &drawnFrame{width: 80, height: 48}
			st.afterPaint(&painter{}, f, nil)
			if st.drawn == nil || st.drawn.width != 80 {
				t.Errorf("drawn = %+v, want the frame recorded", st.drawn)
			}
			b.drain(t, 1)
			if len(*got) != 1 || (*got)[0].In != "Draw" {
				t.Fatalf("panics = %+v, want one from Draw", *got)
			}
		})
	}
}
