package window

import (
	"time"

	"github.com/ebitengine/purego/objc"
)

// pacer puts a window's frames on the display's beat: requests made
// between two refreshes (input, async updates, an animation's next frame)
// make one frame, drawn when the screen next refreshes. With no display
// link (start nil: before macOS 14) a request shows at once, and AppKit's
// display cycle paces it as before.
//
// A display link made before its window is on screen never fires, so the
// link is made only once the window shows (onScreen); until then frames go
// through AppKit (fallback). A started link that does not refresh within
// linkGrace is dropped (reset) and its frame shown through fallback, so no
// frame waits on a dead link.
type pacer struct {
	// show has the view draw; start and stop resume and pause the link
	// (start makes it first, when there is none); reset drops it.
	show, start, stop, reset func()
	// fallback has AppKit draw the view at its next display cycle.
	fallback func()
	// onScreen reports that the window shows, so a link made now fires;
	// nil: always.
	onScreen func() bool
	// after runs f on the main thread after d; nil: no grace check.
	after func(d time.Duration, f func())
	// due: a frame is wanted at the next refresh; running: the link is
	// resumed; ticked: it refreshed since it was resumed; idle counts
	// refreshes since the last frame; started counts resumes; closed: the
	// window is gone.
	due, running, ticked, closed bool
	idle, started                int
}

// pacerIdleTicks is how many refreshes without a frame pause the link: a
// few, so a scroll's next event finds it running, but not to keep waking
// an idle app.
const pacerIdleTicks = 8

// linkGrace is how long a resumed link may go without a refresh before the
// pacer stops trusting it: many refreshes at any display's rate.
const linkGrace = 250 * time.Millisecond

// request asks for a frame.
func (p *pacer) request() {
	switch {
	case p.closed:
	case p.start == nil:
		p.show()
	case p.onScreen != nil && !p.onScreen():
		p.fallback()
	default:
		p.due = true
		if !p.running {
			p.running, p.ticked, p.idle = true, false, 0
			p.started++
			p.start()
			if p.after != nil {
				started := p.started
				p.after(linkGrace, func() { p.check(started) })
			}
		}
	}
}

// check is linkGrace after resume number started: a link still silent
// since then is dead. It is dropped (the next request makes a new one)
// and its frame drawn through AppKit.
func (p *pacer) check(started int) {
	if p.closed || !p.running || p.ticked || p.started != started {
		return
	}
	p.running = false
	p.stop()
	p.reset()
	if p.due {
		p.due = false
		p.fallback()
	}
}

// tick is a refresh of the screen: the frame asked for since the last
// one is drawn now.
func (p *pacer) tick() {
	if !p.running || p.closed {
		return
	}
	p.ticked = true
	if p.due {
		p.due, p.idle = false, 0
		p.show()
		return
	}
	if p.idle++; p.idle >= pacerIdleTicks {
		p.running = false
		p.stop()
	}
}

// close stops the link for good.
func (p *pacer) close() {
	if p.running && p.stop != nil {
		p.stop()
	}
	p.closed, p.running, p.due = true, false, false
}

// newDisplayLink is a paused display link calling view's flatteFrame: on
// every refresh of the screen the view is on, in every run loop mode (live
// resize and menu tracking included); 0 where NSView has none (before
// macOS 14). The link retains the view: invalidate and release it when
// the window closes (closeDisplayLink).
func newDisplayLink(view objc.ID) objc.ID {
	if !hasDisplayLink(view) {
		return 0
	}
	link := view.Send(sel("displayLinkWithTarget:selector:"), view, sel("flatteFrame:"))
	if link == 0 {
		return 0
	}
	link.Send(sel("retain"))
	link.Send(sel("setPaused:"), true)
	link.Send(sel("addToRunLoop:forMode:"), class("NSRunLoop").Send(sel("mainRunLoop")), nsString("kCFRunLoopCommonModes"))
	return link
}

func closeDisplayLink(link objc.ID) {
	link.Send(sel("invalidate"))
	link.Send(sel("release"))
}

// hasDisplayLink reports whether view can make a display link (macOS 14
// and later).
func hasDisplayLink(view objc.ID) bool {
	return objc.Send[bool](view, sel("respondsToSelector:"), sel("displayLinkWithTarget:selector:"))
}

// nsWindowOcclusionStateVisible is NSWindowOcclusionStateVisible: some of
// the window shows on screen.
const nsWindowOcclusionStateVisible = 1 << 1

// onScreen reports whether some of st's window shows on screen.
func (st *windowState) onScreen() bool {
	return st.window != 0 && objc.Send[uint](st.window, sel("occlusionState"))&nsWindowOcclusionStateVisible != 0
}

// startPacing gives st's view its pacer, on a display link where there is
// one, made once the window shows; the view renders and repaints what
// changed in the refresh that asked for it (showFrame).
func (st *windowState) startPacing() {
	view := st.view
	redraw := func() { view.Send(sel("setNeedsDisplay:"), true) }
	st.pace = &pacer{show: st.showFrame, fallback: redraw}
	if !hasDisplayLink(view) {
		st.pace.show = redraw
		return
	}
	st.pace.onScreen = st.onScreen
	st.pace.start = func() {
		if st.link == 0 {
			st.link = newDisplayLink(view)
		}
		if st.link != 0 {
			st.link.Send(sel("setPaused:"), false)
		}
	}
	st.pace.stop = func() {
		if st.link != 0 {
			st.link.Send(sel("setPaused:"), true)
		}
	}
	st.pace.reset = func() {
		if st.link != 0 {
			closeDisplayLink(st.link)
			st.link = 0
		}
	}
	st.pace.after = func(d time.Duration, f func()) {
		time.AfterFunc(d, func() {
			post(func() {
				if states[view] == st {
					f()
				}
			})
		})
	}
}

// requestFrame asks for the window's next frame, at the next refresh.
func (st *windowState) requestFrame() {
	if st.pace == nil {
		if st.view != 0 {
			st.view.Send(sel("setNeedsDisplay:"), true)
		}
		return
	}
	st.pace.request()
}

// stopPacing ends st's pacing, its window closing.
func (st *windowState) stopPacing() {
	if st.pace != nil {
		st.pace.close()
	}
	if st.link != 0 {
		closeDisplayLink(st.link)
		st.link = 0
	}
}
