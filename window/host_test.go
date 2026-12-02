package window

import (
	"context"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/internal/sessionaccess"
)

// cellMetrics: 8pt columns, 16pt lines, 4pt steps, 1pt border; text as
// cells.
var cellMetrics = layout.Metrics{Column: 8, Line: 16, Step: 4, Border: 1}

type fakeBackend struct {
	mu          sync.Mutex
	posted      []func()
	stops       int
	invalidates int
}

func (b *fakeBackend) post(f func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.posted = append(b.posted, f)
}

// drain runs posted functions on the "UI thread" (the test goroutine),
// waiting up to a second for at least want of them.
func (b *fakeBackend) drain(t *testing.T, want int) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	ran := 0
	for ran < want {
		b.mu.Lock()
		fs := b.posted
		b.posted = nil
		b.mu.Unlock()
		for _, f := range fs {
			f()
			ran++
		}
		if ran < want {
			if time.Now().After(deadline) {
				t.Fatalf("only %d of %d posted functions arrived", ran, want)
			}
			time.Sleep(time.Millisecond)
		}
	}
}

type testState struct {
	events    []flatte.Event
	menuPress flatte.MouseEvent
	layouts   int
	count     int
	quitOn    rune
	pointer   flatte.PointerShape
	root      func(*testState) layout.Node
	content   string
	exited    bool
}

func testApp(s *testState) flatte.App[testState] {
	return flatte.App[testState]{
		State: s,
		Handle: func(s *testState, ev flatte.Event, fx flatte.Effects[testState]) {
			s.events = append(s.events, ev)
			switch ev := ev.(type) {
			case flatte.LayoutEvent:
				s.layouts++
			case flatte.KeyEvent:
				if ev.Key == flatte.KeyCharacter && ev.Rune == s.quitOn {
					fx.Quit()
				}
				if ev.Rune == 'g' {
					flatte.Go(fx, "count", func(context.Context) (int, error) { return 41, nil }, func(s *testState, n int, _ error) { s.count = n + 1 })
				}
			}
		},
		View: func(s *testState, ctx flatte.RenderContext) flatte.Frame {
			if s.root == nil {
				return flatte.Frame{Content: s.content, Title: "plain", Cursor: &flatte.Cursor{X: 1, Y: 0}}
			}
			return flatte.Frame{Root: s.root(s), Title: "tree", Pointer: s.pointer}
		},
		OnExit: func(s *testState) { s.exited = true },
	}
}

func newHost[S any](ctx context.Context, app flatte.App[S], m layout.Metrics, post func(func()), stop, invalidate func()) *host {
	return newSessionHost(ctx, flatte.NewSession(ctx, app), m, post, stop, invalidate)
}

func closeTestSession(session *flatte.Session) {
	sessionaccess.Close(session)
}

func newTestHost(t *testing.T, s *testState) (*host, *fakeBackend) {
	return newTestHostWithApp(t, testApp(s))
}

func newTestHostWithApp[S any](t *testing.T, app flatte.App[S]) (*host, *fakeBackend) {
	t.Helper()
	b := &fakeBackend{}
	h := newHost(context.Background(), app, cellMetrics, b.post, func() { b.stops++ }, func() { b.invalidates++ })
	t.Cleanup(func() {
		h.cancel()
		h.session.Cancel()
	})
	return h, b
}

func TestHostResizeInCells(t *testing.T) {
	s := &testState{content: "x"}
	h, _ := newTestHost(t, s)
	h.start(803, 399.9) // 100.375 columns, 24.99 lines
	if len(s.events) != 1 || s.events[0] != (flatte.ResizeEvent{Width: 100, Height: 24}) {
		t.Fatalf("events = %#v, want one ResizeEvent{100 24}", s.events)
	}
	h.resize(803, 399.9) // unchanged: no event
	if len(s.events) != 1 {
		t.Fatalf("an unchanged size delivered %#v", s.events[1:])
	}
}

func TestHostStringFrameIsCellGrid(t *testing.T) {
	s := &testState{content: "hello\nworld"}
	h, _ := newTestHost(t, s)
	h.start(80, 48)
	scene := h.render()
	if h.title != "plain" || h.cursor == nil || *h.cursor != (flatte.Cursor{X: 1, Y: 0}) {
		t.Fatalf("title %q cursor %+v", h.title, h.cursor)
	}
	if len(scene.Ops) != 1 {
		t.Fatalf("ops = %#v", scene.Ops)
	}
	c, ok := scene.Ops[0].(layout.CellsOp)
	if !ok || c.Cols != 10 || c.Lines != 3 || !strings.HasPrefix(c.Content, "hello") {
		t.Fatalf("op = %#v", scene.Ops[0])
	}
	if s.layouts != 0 {
		t.Fatalf("a string frame delivered %d LayoutEvents", s.layouts)
	}
}

func listTree(s *testState) layout.Node {
	rows := []layout.Node{}
	for i := range 3 {
		rows = append(rows, layout.Label{NodeBase: layout.NodeBase{ID: "row" + string(rune('0'+i)), H: layout.Fixed(1)}, Text: "row"})
	}
	return layout.Col{NodeBase: layout.NodeBase{Pad: 1}, Children: []layout.Node{
		layout.Label{Text: "title", Style: layout.TextStyle{Role: layout.TextTitle}},
		layout.Col{NodeBase: layout.NodeBase{ID: "list"}, Children: rows},
	}}
}

func TestHostSettlesLayoutInCells(t *testing.T) {
	s := &testState{root: listTree}
	h, _ := newTestHost(t, s)
	h.start(160, 160)
	h.render()
	if s.layouts != 1 {
		t.Fatalf("layouts = %d, want 1", s.layouts)
	}
	ev := s.events[len(s.events)-1].(flatte.LayoutEvent)
	// The list starts below a 16pt title inside a 4pt pad: y = 20pt,
	// which is line 1 (rounded down); it is three 16pt lines tall.
	if got := ev.Rects["list"]; got != (layout.Rect{X: 0, Y: 1, W: 19, H: 3}) {
		t.Fatalf("list = %+v", got)
	}
	if got := ev.Rects["row1"]; got.H != 1 {
		t.Fatalf("row1 = %+v", got)
	}
	h.render()
	if s.layouts != 1 {
		t.Fatalf("an unchanged layout was delivered again (%d)", s.layouts)
	}
}

func TestHostMouseIsExactInsideTarget(t *testing.T) {
	s := &testState{root: listTree}
	h, _ := newTestHost(t, s)
	h.start(160, 160)
	h.render()
	// row1 spans y 36..52pt. A point 15pt into it is still its line 0, even
	// though y=51 is grid line 3 and row1's origin rounds to grid line 2.
	r := h.scene.Rects["row1"]
	h.mouse(30, r.Y+15, flatte.MouseLeft, flatte.MousePress, 0)
	ev := s.events[len(s.events)-1].(flatte.MouseEvent)
	if ev.Target != "row1" || ev.Y-ev.TargetRect.Y != 0 {
		t.Fatalf("mouse = %+v, want target row1 at local line 0", ev)
	}
	if ev.X-ev.TargetRect.X != 3 { // 30pt - 4pt pad = 26pt = column 3
		t.Fatalf("local column = %d, want 3", ev.X-ev.TargetRect.X)
	}
	// No target: plain grid cells.
	h.mouse(159, 159, flatte.MouseWheelDown, flatte.MousePress, flatte.ModShift)
	ev = s.events[len(s.events)-1].(flatte.MouseEvent)
	if ev.Target != "" || ev.X != 19 || ev.Y != 9 || ev.Mod != flatte.ModShift || ev.Button != flatte.MouseWheelDown {
		t.Fatalf("untargeted mouse = %+v", ev)
	}
}

func TestHostMouseAndHoverTargetRichTextRun(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node {
		return layout.Row{
			Align: layout.AlignStart,
			Children: []layout.Node{layout.Label{
				NodeBase: layout.NodeBase{ID: "label", W: layout.Fixed(5)},
				Wrap:     true,
				Runs:     []layout.Run{{Text: "abc "}, {Text: "link", ID: "link"}},
			}},
		}
	}}
	h, _ := newTestHost(t, s)
	h.start(160, 80)
	h.render()

	shape, _ := h.hover(1, 17)
	if shape != pointerHand || h.pres.hovered != "link" {
		t.Fatalf("hover = %v on %q, want a hand on link", shape, h.pres.hovered)
	}
	h.mouse(1, 17, flatte.MouseLeft, flatte.MousePress, 0)
	ev := s.events[len(s.events)-1].(flatte.MouseEvent)
	if ev.Target != "link" || ev.TargetRect != (layout.Rect{Y: 1, W: 4, H: 1}) {
		t.Fatalf("mouse = %+v, want the link's visible run rectangle", ev)
	}
}

func TestPageHostRoutesMenuKeysAsMenuEvents(t *testing.T) {
	s := &testState{content: "ready"}
	app := testApp(s)
	app.Menus = func(*testState) []flatte.Menu {
		return []flatte.Menu{{Title: "Actions", Items: []flatte.MenuItem{{ID: "toggle", Label: "Toggle", Keys: []flatte.KeyEvent{{Key: flatte.KeyCharacter, Rune: 'x'}}}}}}
	}
	h, _ := newTestHostWithApp(t, app)
	h.page = true
	h.start(160, 80)
	h.key(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'x'})
	if len(s.events) == 0 {
		t.Fatal("key did not reach the app")
	}
	if got, ok := s.events[len(s.events)-1].(flatte.MenuEvent); !ok || got.ID != "toggle" {
		t.Fatalf("last event = %#v, want MenuEvent{ID: toggle}", s.events[len(s.events)-1])
	}
}

func TestHostAsyncUpdatesArriveOnUIThread(t *testing.T) {
	s := &testState{content: "x"}
	h, b := newTestHost(t, s)
	h.start(80, 16)
	before := b.invalidates
	h.key(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'g'})
	if s.count != 0 {
		t.Fatal("async result applied before it was posted")
	}
	b.drain(t, 1)
	if s.count != 42 {
		t.Fatalf("count = %d, want 42", s.count)
	}
	if b.invalidates < before+2 {
		t.Fatalf("invalidates = %d, want a redraw after the key and after the update", b.invalidates)
	}
}

func TestHostQuit(t *testing.T) {
	s := &testState{content: "x", quitOn: 'q'}
	h, b := newTestHost(t, s)
	h.start(80, 16)
	h.key(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'q'})
	if b.stops != 1 {
		t.Fatalf("stops = %d after fx.Quit", b.stops)
	}
	// Ctrl-C is the app's to handle; the window quits with ⌘Q or close.
	s2 := &testState{content: "x"}
	h2, b2 := newTestHost(t, s2)
	h2.start(80, 16)
	h2.key(flatte.KeyEvent{Key: flatte.KeyCtrlC})
	if b2.stops != 0 || s2.events[len(s2.events)-1] != (flatte.KeyEvent{Key: flatte.KeyCtrlC}) {
		t.Fatalf("Ctrl-C: stops %d, events %#v", b2.stops, s2.events)
	}
	h.close()
	closeTestSession(h.session)
	if !s.exited {
		t.Fatal("OnExit not called on close")
	}
}

func TestHostQuitDuringLayout(t *testing.T) {
	s := &testState{root: listTree}
	app := testApp(s)
	handle := app.Handle
	app.Handle = func(s *testState, ev flatte.Event, fx flatte.Effects[testState]) {
		handle(s, ev, fx)
		if _, ok := ev.(flatte.LayoutEvent); ok {
			fx.Quit()
		}
	}
	b := &fakeBackend{}
	h := newHost(context.Background(), app, cellMetrics, b.post, func() { b.stops++ }, func() {})
	t.Cleanup(h.cancel)
	h.start(160, 160)
	h.render()
	if b.stops != 1 {
		t.Fatalf("stops = %d after a quit while settling", b.stops)
	}
}

func TestHostLayoutPassesAreBounded(t *testing.T) {
	// An app whose geometry changes on every LayoutEvent still paints.
	s := &testState{}
	s.root = func(s *testState) layout.Node {
		return layout.Col{Children: []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "grow", H: layout.Fixed(s.layouts + 1)}, Text: "x"}}}
	}
	h, _ := newTestHost(t, s)
	h.start(80, 400)
	h.render()
	if s.layouts != maxLayoutPasses {
		t.Fatalf("layouts = %d, want the %d-pass bound", s.layouts, maxLayoutPasses)
	}
}

func TestWheelAccumulator(t *testing.T) {
	var w wheelAccumulator
	got := []int{w.notches(6, 16), w.notches(6, 16), w.notches(6, 16), w.notches(-40, 16), w.notches(1e9, 0)}
	want := []int{0, 0, 1, -2, 0}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("notches = %v, want %v", got, want)
		}
	}
}

func TestHostWheelBurstLaysOutOnce(t *testing.T) {
	views := 0
	s := &testState{root: func(*testState) layout.Node {
		views++
		return layout.Col{Children: []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "list"}, Text: "rows"}}}
	}}
	h, _ := newTestHost(t, s)
	h.start(160, 64)
	h.render()
	r := h.scene.Rects["list"]
	h.mouse(1, 1, flatte.MouseLeft, flatte.MousePress, 0) // dirties the frame
	h.mouse(1, 1, flatte.MouseLeft, flatte.MouseRelease, 0)
	before, n := views, len(s.events)
	h.wheel(r.X+1, r.Y+1, flatte.MouseWheelDown, 5, flatte.ModShift)
	if views-before != 1 {
		t.Fatalf("a 5-notch burst laid the frame out %d times, want 1", views-before)
	}
	h.render() // the next frame delivers the gathered turns
	got := s.events[n:]
	if len(got) != 5 {
		t.Fatalf("events %#v, want 5 wheel presses", got)
	}
	for _, ev := range got {
		m, ok := ev.(flatte.MouseEvent)
		if !ok || m.Target != "list" || m.Button != flatte.MouseWheelDown || m.Action != flatte.MousePress || m.Mod != flatte.ModShift {
			t.Fatalf("event %#v", ev)
		}
	}
}

func TestHostWheelGathersEventsUntilTheNextFrame(t *testing.T) {
	views := 0
	s := &testState{root: func(*testState) layout.Node {
		views++
		return layout.Col{Children: []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "list"}, Text: "rows"}}}
	}}
	h, _ := newTestHost(t, s)
	h.start(160, 64)
	h.render()
	r := h.scene.Rects["list"]
	before, n := views, len(s.events)
	for range 20 { // a fast flick: many events within one frame
		h.wheel(r.X+1, r.Y+1, flatte.MouseWheelDown, 2, 0)
	}
	if len(s.events) != n || views != before {
		t.Fatalf("scrolling was handled before the frame: %d events, %d views", len(s.events)-n, views-before)
	}
	h.render()
	if got := len(s.events) - n; got != 40 {
		t.Fatalf("delivered %d turns, want 40", got)
	}
	if views-before != 1 {
		t.Fatalf("20 scroll events laid out %d times, want 1", views-before)
	}
	// Another event first delivers the scrolling that came before it.
	h.wheel(r.X+1, r.Y+1, flatte.MouseWheelUp, 1, 0)
	h.handle(flatte.KeyEvent{Key: flatte.KeyEnter})
	last := s.events[len(s.events)-2:]
	if m, ok := last[0].(flatte.MouseEvent); !ok || m.Button != flatte.MouseWheelUp {
		t.Fatalf("order %#v", last)
	}
}

func TestHostHit(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "top"}, Text: "x"}, layout.Label{Text: "plain"}}}
	}}
	h, _ := newTestHost(t, s)
	h.start(160, 64)
	r := h.fresh().Rects["top"]
	if got := h.hit(r.X+1, r.Y+1); got != "top" {
		t.Fatalf("hit on the label = %q", got)
	}
	if got := h.hit(150, 60); got != "" {
		t.Fatalf("hit on nothing = %q", got)
	}
}

func TestHostViewsAreGraphical(t *testing.T) {
	var got flatte.RenderContext
	s := &testState{content: "x"}
	app := testApp(s)
	app.View = func(_ *testState, ctx flatte.RenderContext) flatte.Frame {
		got = ctx
		return flatte.Frame{Content: "x"}
	}
	h := newHost(context.Background(), app, cellMetrics, func(func()) {}, func() {}, func() {})
	t.Cleanup(h.cancel)
	h.start(80, 16)
	h.render()
	if !got.Graphical {
		t.Fatal("a window's view is not told it is graphical")
	}
}

type captureMedia struct {
	updates []*flatte.NowPlaying
	closed  int
}

func (m *captureMedia) Update(item *flatte.NowPlaying) {
	if item == nil {
		m.updates = append(m.updates, nil)
		return
	}
	copy := *item
	m.updates = append(m.updates, &copy)
}
func (m *captureMedia) Close() { m.closed++ }

func TestHostNowPlayingSnapshotAndMediaCommandLifecycle(t *testing.T) {
	s := &testState{content: "x"}
	app := testApp(s)
	item := &flatte.NowPlaying{Title: "Track", Artist: "Artist", Album: "Album", Duration: time.Minute, Position: 10 * time.Second, Playing: true, CanNext: true, CanPrevious: true}
	app.NowPlaying = func(*testState) *flatte.NowPlaying { return item }
	b := &fakeBackend{}
	h := newHost(context.Background(), app, cellMetrics, b.post, func() {}, func() {})
	t.Cleanup(h.cancel)
	media := &captureMedia{}
	h.media = media
	h.start(80, 16)
	if len(media.updates) == 0 || media.updates[len(media.updates)-1] == nil || *media.updates[len(media.updates)-1] != *item {
		t.Fatalf("initial media snapshot = %+v", media.updates)
	}

	item = nil
	h.handle(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'x'})
	if media.updates[len(media.updates)-1] != nil {
		t.Fatalf("nil media snapshot was not forwarded: %+v", media.updates[len(media.updates)-1])
	}
	eventsBefore := len(s.events)
	h.mediaCommand(flatte.MediaNext)
	if len(s.events) != eventsBefore {
		t.Fatal("native command mutated app state before the UI-loop post ran")
	}
	b.drain(t, 1)
	if len(s.events) != eventsBefore+1 {
		t.Fatalf("media command event count = %d, want %d", len(s.events), eventsBefore+1)
	}
	got, ok := s.events[len(s.events)-1].(flatte.MediaEvent)
	if !ok || got.Command != flatte.MediaNext {
		t.Fatalf("last event = %#v, want MediaNext", s.events[len(s.events)-1])
	}

	h.close()
	if media.closed != 1 {
		t.Fatalf("media backend closed %d times", media.closed)
	}
	h.mediaCommand(flatte.MediaPlay)
	b.drain(t, 1)
	if len(s.events) != eventsBefore+1 {
		t.Fatalf("queued command arrived after close: %#v", s.events[eventsBefore+1:])
	}
}

// With WithPreciseScrolling a trackpad's deltas arrive as fractions of a
// line, one event per frame; without it, as whole notches.
func TestHostPreciseScrolling(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "list"}, Text: "rows"}}}
	}}
	h, _ := newTestHost(t, s)
	sessionaccess.SetPreciseScrolling(h.session, true)
	h.start(160, 64)
	h.render()
	r := h.scene.Rects["list"]
	line := cellMetrics.Line
	var acc wheelAccumulator
	n := len(s.events)
	for range 3 { // a quarter line each, content moving toward the end
		h.scrollPoints(r.X+1, r.Y+1, -line/4, &acc, 0)
	}
	h.render()
	got := s.events[n:]
	if len(got) != 1 {
		t.Fatalf("events %#v, want one gathered event", got)
	}
	m := got[0].(flatte.MouseEvent)
	if m.Button != flatte.MouseWheelDown || m.Target != "list" || math.Abs(m.Scroll-0.75) > 1e-9 || m.ScrollLines() != m.Scroll {
		t.Fatalf("event %#v, want 0.75 lines down on list", m)
	}
	// Reversing direction delivers what came before first.
	n = len(s.events)
	h.scrollPoints(r.X+1, r.Y+1, -line/2, &acc, 0)
	h.scrollPoints(r.X+1, r.Y+1, line, &acc, 0)
	h.render()
	got = s.events[n:]
	if len(got) != 2 || got[0].(flatte.MouseEvent).Scroll != 0.5 || got[1].(flatte.MouseEvent).Scroll != -1 {
		t.Fatalf("reversal events %#v", got)
	}

	sessionaccess.SetPreciseScrolling(h.session, false)
	n = len(s.events)
	for range 3 {
		h.scrollPoints(r.X+1, r.Y+1, -line/2, &acc, 0)
	}
	h.render()
	got = s.events[n:]
	if len(got) != 1 || got[0].(flatte.MouseEvent).Scroll != 1 || got[0].(flatte.MouseEvent).Button != flatte.MouseWheelDown {
		t.Fatalf("whole-notch events %#v, want one notch down", got)
	}
}

// A box that asks is reported left, once, when the pointer goes elsewhere.
func TestLeaveEvent(t *testing.T) {
	report := false
	s := &testState{}
	s.root = func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{
			layout.Row{NodeBase: layout.NodeBase{ID: "strip", H: layout.Fixed(1), Box: layout.Box{ReportLeave: report}}, Children: []layout.Node{
				layout.Label{NodeBase: layout.NodeBase{ID: "tab"}, Text: "tab"}, layout.NewSpacer(),
			}},
			layout.Label{NodeBase: layout.NodeBase{ID: "below"}, Text: "below"},
		}}
	}
	h, _ := newTestHost(t, s)
	h.start(160, 64)
	h.render()
	strip, below := h.scene.Rects["strip"], h.scene.Rects["below"]
	leaves := func() (out []flatte.LeaveEvent) {
		for _, ev := range s.events {
			if l, ok := ev.(flatte.LeaveEvent); ok {
				out = append(out, l)
			}
		}
		return
	}
	h.hover(strip.X+1, strip.Y+1)
	h.hover(below.X+1, below.Y+1)
	if n := leaves(); len(n) != 0 {
		t.Fatalf("not asked for: %v", n)
	}
	h.hover(strip.X+1, strip.Y+1)
	report = true // asked for with the pointer already there
	h.handle(flatte.PasteEvent{})
	h.render()
	h.hover(strip.X+strip.W-1, strip.Y+1) // still on the strip
	if n := leaves(); len(n) != 0 {
		t.Fatalf("within the strip: %v", n)
	}
	h.hover(-1, -1) // out of the window
	h.hover(below.X+1, below.Y+1)
	if n := leaves(); len(n) != 1 || n[0].ID != "strip" {
		t.Fatalf("leaves %v", n)
	}
}

// A sideways swipe arrives as wheel-left and wheel-right, in columns.
func TestScrollAcross(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "list"}, Text: "rows"}}}
	}}
	h, _ := newTestHost(t, s)
	sessionaccess.SetPreciseScrolling(h.session, true)
	h.start(160, 64)
	h.render()
	var acc wheelAccumulator
	n := len(s.events)
	h.scrollAcross(1, 1, -cellMetrics.Column/2, &acc, 0)
	h.scrollAcross(1, 1, -cellMetrics.Column, &acc, 0)
	h.scrollAcross(1, 1, cellMetrics.Column*2, &acc, 0)
	h.scrollAcross(1, 1, math.NaN(), &acc, 0)
	h.render()
	got := s.events[n:]
	if len(got) != 2 {
		t.Fatalf("events %#v", got)
	}
	r, l := got[0].(flatte.MouseEvent), got[1].(flatte.MouseEvent)
	if r.Button != flatte.MouseWheelRight || r.Scroll != 1.5 || l.Button != flatte.MouseWheelLeft || l.Scroll != -2 {
		t.Fatalf("%#v %#v", r, l)
	}
	sessionaccess.SetPreciseScrolling(h.session, false)
	n = len(s.events)
	h.scrollAcross(1, 1, -cellMetrics.Column*2, &acc, 0)
	h.render()
	if got = s.events[n:]; len(got) != 2 || got[0].(flatte.MouseEvent).Button != flatte.MouseWheelRight {
		t.Fatalf("notches %#v", got)
	}
}

// A window reports the pointer in fractional cells too, in the target's
// frame like X and Y.
func TestHostPrecisePointer(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "top"}, Text: "x"}}}
	}}
	h, _ := newTestHost(t, s)
	h.start(160, 64)
	h.render()
	n := len(s.events)
	x, y := 2.5*cellMetrics.Column, 0.25*cellMetrics.Line
	h.mouse(x, y, flatte.MouseLeft, flatte.MousePress, 0)
	m := s.events[n].(flatte.MouseEvent)
	px, py := m.Point()
	if !m.HasPrecise || math.Abs(px-2.5) > 1e-9 || math.Abs(py-0.25) > 1e-9 || m.X != 2 || m.Y != 0 {
		t.Fatalf("pointer %#v, want (2.5, 0.25) over cell (2, 0)", m)
	}
}
