package window

import "github.com/ebitengine/purego/objc"

// pacer puts a window's frames on the display's beat: requests made
// between two refreshes (input, async updates, an animation's next frame)
// make one frame, drawn when the screen next refreshes. With no display
// link (start nil: before macOS 14) a request shows at once, and AppKit's
// display cycle paces it as before.
type pacer struct {
	// show has the view draw; start and stop resume and pause the link.
	show, start, stop func()
	// due: a frame is wanted at the next refresh; running: the link is
	// resumed; idle counts refreshes since the last frame; closed: the
	// window is gone.
	due, running, closed bool
	idle                 int
}

// pacerIdleTicks is how many refreshes without a frame pause the link: a
// few, so a scroll's next event finds it running, but not to keep waking
// an idle app.
const pacerIdleTicks = 8

// request asks for a frame.
func (p *pacer) request() {
	switch {
	case p.closed:
	case p.start == nil:
		p.show()
	default:
		p.due = true
		if !p.running {
			p.running, p.idle = true, 0
			p.start()
		}
	}
}

// tick is a refresh of the screen: the frame asked for since the last
// one is drawn now.
func (p *pacer) tick() {
	if !p.running || p.closed {
		return
	}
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
	if !objc.Send[bool](view, sel("respondsToSelector:"), sel("displayLinkWithTarget:selector:")) {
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

// startPacing gives st's view its pacer, on a display link where there is
// one; the view draws in the refresh that asked for it.
func (st *windowState) startPacing() {
	view := st.view
	st.pace = &pacer{show: func() {
		view.Send(sel("setNeedsDisplay:"), true)
		view.Send(sel("displayIfNeeded"))
	}}
	if st.link = newDisplayLink(view); st.link != 0 {
		link := st.link
		st.pace.start = func() { link.Send(sel("setPaused:"), false) }
		st.pace.stop = func() { link.Send(sel("setPaused:"), true) }
	} else {
		st.pace.show = func() { view.Send(sel("setNeedsDisplay:"), true) }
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
