package window

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte/flatui/layout"
)

// fakeLink records what the pacer asks of its display link and of
// AppKit, and holds the grace checks it scheduled.
type fakeLink struct {
	starts, stops, resets, shows, fallbacks int
	hidden                                  bool // the window is not on screen
	checks                                  []func()
}

func newFakePacer(link bool) (*pacer, *fakeLink) {
	f := &fakeLink{}
	p := &pacer{show: func() { f.shows++ }, fallback: func() { f.fallbacks++ }}
	if link {
		p.start, p.stop, p.reset = func() { f.starts++ }, func() { f.stops++ }, func() { f.resets++ }
		p.onScreen = func() bool { return !f.hidden }
		p.after = func(d time.Duration, check func()) {
			if d != linkGrace {
				panic("unexpected wait")
			}
			f.checks = append(f.checks, check)
		}
	}
	return p, f
}

// runChecks runs the grace checks scheduled so far, as their time passing.
func (f *fakeLink) runChecks() {
	checks := f.checks
	f.checks = nil
	for _, c := range checks {
		c()
	}
}

// Requests between two refreshes make one frame, drawn on the refresh.
func TestPacerCoalescesRequestsIntoOneFrame(t *testing.T) {
	p, f := newFakePacer(true)
	for range 5 {
		p.request()
	}
	if f.shows != 0 || f.starts != 1 {
		t.Fatalf("before the refresh: shows %d starts %d, want 0 and 1", f.shows, f.starts)
	}
	p.tick()
	if f.shows != 1 {
		t.Fatalf("shows %d after a refresh, want 1", f.shows)
	}
	p.tick()
	if f.shows != 1 {
		t.Fatalf("shows %d after an idle refresh, want still 1", f.shows)
	}
	p.request()
	if f.starts != 1 {
		t.Fatalf("starts %d while running, want 1", f.starts)
	}
	p.tick()
	if f.shows != 2 {
		t.Fatalf("shows %d, want 2", f.shows)
	}
}

// An idle link stops after a few refreshes and starts again on a request.
func TestPacerStopsWhenIdle(t *testing.T) {
	p, f := newFakePacer(true)
	p.request()
	p.tick()
	for range pacerIdleTicks - 1 {
		p.tick()
	}
	if f.stops != 0 {
		t.Fatalf("stopped after %d idle refreshes, want %d", pacerIdleTicks-1, pacerIdleTicks)
	}
	p.tick()
	if f.stops != 1 {
		t.Fatalf("stops %d, want 1", f.stops)
	}
	p.tick() // a late refresh after stopping changes nothing
	if f.stops != 1 {
		t.Fatalf("stops %d after a late refresh, want 1", f.stops)
	}
	p.request()
	if f.starts != 2 {
		t.Fatalf("starts %d, want 2", f.starts)
	}
}

// Without a display link a request shows at once, as
// AppKit's own display cycle then paces it.
func TestPacerWithoutLinkShowsAtOnce(t *testing.T) {
	p, f := newFakePacer(false)
	p.request()
	p.request()
	if f.shows != 2 {
		t.Fatalf("shows %d, want 2", f.shows)
	}
	p.tick()
	if f.shows != 2 {
		t.Fatalf("shows %d after a tick, want 2", f.shows)
	}
}

// Before the window shows, frames go through AppKit and no link starts: a
// link made then never fires. Once it shows, the link paces them.
func TestPacerWaitsForTheWindowOnScreen(t *testing.T) {
	p, f := newFakePacer(true)
	f.hidden = true
	p.request()
	p.request()
	if f.fallbacks != 2 || f.starts != 0 || p.due {
		t.Fatalf("hidden: fallbacks %d starts %d due %v, want 2, 0, false", f.fallbacks, f.starts, p.due)
	}
	f.hidden = false
	p.request()
	if f.starts != 1 || f.fallbacks != 2 {
		t.Fatalf("shown: starts %d fallbacks %d, want 1 and 2", f.starts, f.fallbacks)
	}
	p.tick()
	if f.shows != 1 {
		t.Fatalf("shows %d, want 1", f.shows)
	}
}

// A link that never refreshes (the startup freeze: a link made too early
// stayed silent, so every frame after the first waited forever) is dropped
// after linkGrace; its frame shows through AppKit and the next request
// makes a new link.
func TestPacerDropsASilentLink(t *testing.T) {
	p, f := newFakePacer(true)
	p.request()
	p.request()
	if len(f.checks) != 1 {
		t.Fatalf("grace checks %d, want 1", len(f.checks))
	}
	f.runChecks()
	if f.stops != 1 || f.resets != 1 || f.fallbacks != 1 || p.due || p.running {
		t.Fatalf("after grace: stops %d resets %d fallbacks %d due %v running %v", f.stops, f.resets, f.fallbacks, p.due, p.running)
	}
	p.tick() // a late refresh from the dropped link changes nothing
	if f.shows != 0 {
		t.Fatalf("shows %d from a dropped link", f.shows)
	}
	p.request()
	if f.starts != 2 {
		t.Fatalf("starts %d, want a new link (2)", f.starts)
	}
	p.tick()
	f.runChecks()
	if f.shows != 1 || f.resets != 1 {
		t.Fatalf("live link: shows %d resets %d, want 1 and 1", f.shows, f.resets)
	}
}

// The grace check keeps a link that refreshed, and one resumed again
// since: only the resume it was scheduled for counts.
func TestPacerKeepsALiveLink(t *testing.T) {
	p, f := newFakePacer(true)
	p.request()
	p.tick()
	f.runChecks()
	if f.resets != 0 || !p.running {
		t.Fatalf("refreshed link dropped: resets %d running %v", f.resets, p.running)
	}
	for range pacerIdleTicks {
		p.tick()
	}
	p.request() // resumed after idling: a check of its own
	stale := f.checks
	f.checks = nil
	p.started++ // as if resumed once more before the check ran
	for _, c := range stale {
		c()
	}
	if f.resets != 0 {
		t.Fatalf("a stale check dropped the link: resets %d", f.resets)
	}
}

// A closed window's pacer stops its link and ignores requests.
func TestPacerClose(t *testing.T) {
	p, f := newFakePacer(true)
	p.request()
	p.close()
	if f.stops != 1 {
		t.Fatalf("stops %d, want 1", f.stops)
	}
	p.request()
	p.tick()
	if f.shows != 0 || f.starts != 1 {
		t.Fatalf("after close: shows %d starts %d", f.shows, f.starts)
	}
}

// A registered view gets a display link once a frame is requested with
// its window on screen, which refreshes it on the main thread; unregistering
// frees the link.
func TestWindowPacesOnDisplayLink(t *testing.T) {
	needDisplay(t)
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	cls, err := registerViewClass()
	if err != nil {
		t.Fatal(err)
	}
	view := objc.ID(cls).Send(sel("alloc")).Send(sel("initWithFrame:"), cgRect(0, 0, 10, 10))
	defer view.Send(sel("release"))
	r, err := newSnapshotRenderer(snapApp(func() layout.Node { return layout.Label{Text: "paced"} }), Options{}, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer r.close()
	st := &windowState{view: view, ui: r.host.surface, m: r.state.m, th: r.state.th}
	register(st)
	if st.pace == nil || st.pace.start == nil {
		unregister(st)
		t.Fatal("not paced on a display link")
	}
	st.pace.onScreen = func() bool { return false }
	st.requestFrame() // the window is not on screen: AppKit draws it, no link yet
	if st.link != nil || st.pace.running {
		t.Fatal("a link made for a window off screen")
	}
	st.pace.onScreen = func() bool { return true }
	st.requestFrame()
	if st.link == nil || !st.pace.running {
		t.Fatal("no display link once on screen")
	}
	unregister(st)
	if st.link != nil || !st.pace.closed {
		t.Error("unregister left the link")
	}
}

// The display link refreshes within a few frames of being started, and
// again after stopping and starting: a silent link (as NSView's
// CADisplayLink is in a Go process) left every frame to the 250 ms grace
// fallback, so a hover on an idle window showed half a second late.
func TestVsyncRefreshesSoonAfterStart(t *testing.T) {
	needDisplay(t)
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	if err := loadCoreVideo(); err != nil {
		t.Fatal(err)
	}
	refreshed := make(chan struct{}, 1)
	was := vsyncAsync
	vsyncAsync = func(v *vsync) {
		v.pending.Store(false)
		select {
		case refreshed <- struct{}{}:
		default:
		}
	}
	defer func() { vsyncAsync = was }()
	v := newVsync(0)
	if v == nil {
		t.Fatal("no display link")
	}
	defer v.close()
	for round := range 2 {
		start := time.Now()
		v.start(0)
		select {
		case <-refreshed:
			t.Logf("round %d: first refresh after %v", round, time.Since(start))
		case <-time.After(100 * time.Millisecond):
			t.Fatalf("round %d: no refresh within 100ms of starting the link", round)
		}
		v.stop()
		select { // one already in flight may land
		case <-refreshed:
		default:
		}
	}
}

// A window's view is layer-backed, redrawn (not scaled) as it resizes.
func TestWindowViewIsLayerBacked(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	onMain(func() {
		class("NSApplication").Send(sel("sharedApplication"))
		cls, err := registerViewClass()
		if err != nil {
			t.Error(err)
			return
		}
		win, view := makeWindow(cls, layout.Metrics{Column: 8, Line: 20}, "layer", 20, 5, 20, 4, "", chrome{})
		defer win.Send(sel("release"))
		defer view.Send(sel("release"))
		if !objc.Send[bool](view, sel("wantsLayer")) || view.Send(sel("layer")) == 0 {
			t.Error("view not layer-backed")
		}
		if p := objc.Send[int](view, sel("layerContentsRedrawPolicy")); p != nsLayerRedrawDuringViewResize {
			t.Errorf("redraw policy %d", p)
		}
		if objc.Send[bool](view, sel("isOpaque")) {
			t.Error("a view with no window state claims to be opaque")
		}
	})
}
