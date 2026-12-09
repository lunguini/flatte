package window

import (
	"testing"

	"github.com/ebitengine/purego/objc"
)

// fakeLink records what the pacer asks of its display link.
type fakeLink struct{ starts, stops, shows int }

func newFakePacer(link bool) (*pacer, *fakeLink) {
	f := &fakeLink{}
	p := &pacer{show: func() { f.shows++ }}
	if link {
		p.start, p.stop = func() { f.starts++ }, func() { f.stops++ }
	}
	return p, f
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

// Without a display link (before macOS 14) a request shows at once, as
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

// A registered view gets a paused display link (macOS 14 and later), which
// a frame request resumes; unregistering invalidates it.
func TestWindowPacesOnDisplayLink(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	cls, err := registerViewClass()
	if err != nil {
		t.Fatal(err)
	}
	view := objc.ID(cls).Send(sel("alloc")).Send(sel("initWithFrame:"), cgRect(0, 0, 10, 10))
	defer view.Send(sel("release"))
	if !objc.Send[bool](view, sel("respondsToSelector:"), sel("flatteFrame:")) {
		t.Fatal("view does not answer flatteFrame:")
	}
	st := &windowState{view: view}
	register(st)
	if !objc.Send[bool](view, sel("respondsToSelector:"), sel("displayLinkWithTarget:selector:")) {
		unregister(st)
		t.Skip("no NSView display link before macOS 14")
	}
	if st.link == 0 || st.pace == nil || st.pace.start == nil {
		t.Fatal("no display link")
	}
	if !objc.Send[bool](st.link, sel("isPaused")) {
		t.Error("an idle window's link runs")
	}
	st.requestFrame()
	if objc.Send[bool](st.link, sel("isPaused")) {
		t.Error("a requested frame left the link paused")
	}
	view.Send(sel("flatteFrame:"), st.link) // the refresh draws it
	if st.pace.due {
		t.Error("the refresh left the frame due")
	}
	unregister(st)
	if st.link != 0 || !st.pace.closed {
		t.Error("unregister left the link")
	}
}
