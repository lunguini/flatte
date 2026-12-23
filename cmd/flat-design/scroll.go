package main

import (
	"math"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// Every page scrolls the same way: a Scroll view over the page (its
// content), a scroll bar beside it, and the place in State.scroll — whole
// rows in a terminal, any fraction of a line in a window (a trackpad
// glides), clamped from the solved geometry each layout.
const (
	idView    = "view"
	idContent = "content"
	idBar     = "bar"
	// wheelLines is how far one notch of a wheel scrolls.
	wheelLines = 3
)

// scrolled is the page in its Scroll view, the scroll bar beside it.
func (s *State) scrolled(page layout.Node) layout.Node {
	at := s.scroll[s.page]
	whole := math.Floor(at)
	return layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1), Box: layout.Box{Fill: layout.FillContent}}, Children: []layout.Node{
		layout.Scroll{
			NodeBase:     layout.NodeBase{ID: idView, W: layout.Grow(1), H: layout.Grow(1)},
			OffsetY:      int(whole),
			OffsetPoints: (at - whole) * s.line,
			Child:        layout.Col{NodeBase: layout.NodeBase{ID: idContent, W: layout.Grow(1)}, Children: []layout.Node{page}},
		},
		s.scrollBar(),
	}}
}

// scrollBar is where the page is: blank when it fits.
func (s *State) scrollBar() layout.ScrollBar {
	return layout.ScrollBar{NodeBase: layout.NodeBase{ID: idBar, H: layout.Grow(1)},
		Offset: int(s.scroll[s.page]), Visible: s.rects[idView].H, Total: s.rects[idContent].H}
}

// laidOut keeps the solved geometry, scrolls to a section or control the
// last input asked for once its page is laid out, and keeps the place
// within the page.
func (s *State) laidOut(e flatte.LayoutEvent) {
	if e.Window != "" {
		return
	}
	s.rects, s.points, s.line = e.Rects, e.PointRects, e.Line
	if r, ok := s.rects[idNotes]; ok { // rows, wrap and paging follow what shows
		s.notes.SetSize(max(r.W, 1), max(r.H, 1))
	}
	if s.pending != "" {
		if _, ok := s.rects[s.frame(s.pending)]; ok {
			if s.pending == s.focus {
				s.reveal(s.pending)
			} else {
				s.jumpTo(s.pending)
			}
			s.pending = ""
		}
	}
	s.setScroll(s.scroll[s.page])
}

// end is how far the page scrolls, in lines: in points in a window, where
// whole cells would stop short of the end.
func (s *State) end() float64 {
	if v, ok := s.points[idView]; ok && s.line > 0 {
		return max((s.points[idContent].H-v.H)/s.line, 0)
	}
	return float64(max(s.rects[idContent].H-s.rects[idView].H, 0))
}

// viewLines is the view's height in lines.
func (s *State) viewLines() float64 {
	if v, ok := s.points[idView]; ok && s.line > 0 {
		return v.H / s.line
	}
	return float64(s.rects[idView].H)
}

// setScroll moves the page to at, within its ends (whole rows in a
// terminal).
func (s *State) setScroll(at float64) {
	if math.IsNaN(at) {
		at = 0
	}
	at = min(max(at, 0), s.end())
	if s.line == 0 {
		at = math.Floor(at)
	}
	s.scroll[s.page] = at
}

// frame is the ID of the node a control is drawn in: its own, or for a
// select laid out inline its radio group's or segments' track ("id:group",
// "id:track"), which flatui names apart from the control so that a press
// between options is no press on a pop-up button.
func (s *State) frame(id string) string {
	for _, f := range []string{id, id + ":track", id + ":group"} {
		if _, ok := s.rects[f]; ok {
			return f
		}
	}
	return id
}

// span is where node id starts and ends in the page, in lines (the same
// at every offset).
func (s *State) span(id string) (start, end float64, ok bool) {
	id = s.frame(id)
	if s.line > 0 {
		if r, ok := s.points[id]; ok {
			c := s.points[idContent]
			return (r.Y - c.Y) / s.line, (r.Y + r.H - c.Y) / s.line, true
		}
	}
	r, ok := s.rects[id]
	if !ok {
		return 0, 0, false
	}
	c := s.rects[idContent]
	return float64(r.Y - c.Y), float64(r.Y + r.H - c.Y), true
}

// reveal scrolls as little as shows node id, with a line to spare: the
// focused control.
func (s *State) reveal(id string) {
	start, end, ok := s.span(id)
	if !ok {
		return
	}
	at, view := s.scroll[s.page], s.viewLines()
	switch {
	case start-1 < at:
		at = start - 1
	case end+1 > at+view:
		at = end + 1 - view
	}
	s.setScroll(at)
}

// jumpTo scrolls node id to the top of the view.
func (s *State) jumpTo(id string) {
	if start, _, ok := s.span(id); ok {
		s.setScroll(start)
	}
}

// showSection opens the Components page at section id.
func (s *State) showSection(id string) {
	s.focus, s.byKey = "", false
	if s.page == pageComponents {
		if _, ok := s.rects[id]; ok {
			s.jumpTo(id)
			return
		}
	}
	s.setPage(pageComponents)
	s.pending = id
}

// currentSection is the Components page's section at the top of the view
// (the last when scrolled to the end), or -1 on another page.
func (s *State) currentSection() int {
	if s.page != pageComponents {
		return -1
	}
	at, current := s.scroll[s.page], 0
	if end := s.end(); end > 0 && at >= end-0.5 {
		return len(sections) - 1
	}
	for i, sec := range sections {
		if start, _, ok := s.span(sec.id); ok && start <= at+1 {
			current = i
		}
	}
	return current
}

// scrollKey scrolls the page a view at a time (PageUp, PageDown) or to an
// end (Home, End); it reports whether it used the key.
func (s *State) scrollKey(e flatte.KeyEvent) bool {
	page := max(s.viewLines()-2, 1)
	at := s.scroll[s.page]
	switch e.Key {
	case flatte.KeyPageDown:
		at += page
	case flatte.KeyPageUp:
		at -= page
	case flatte.KeyHome:
		at = 0
	case flatte.KeyEnd:
		at = s.end()
	default:
		return false
	}
	s.setScroll(at)
	return true
}

// scrollMouse scrolls the page for the wheel over it (by the trackpad's
// fraction of a line in a window) and for a press or drag on the scroll
// bar; it reports whether it used the event.
func (s *State) scrollMouse(e flatte.MouseEvent) bool {
	if e.Button == flatte.MouseWheelUp || e.Button == flatte.MouseWheelDown {
		if !s.rects[idView].Contains(e.X, e.Y) && !s.rects[idBar].Contains(e.X, e.Y) {
			return false
		}
		n := e.ScrollLines()
		if !e.HasPrecise {
			n *= wheelLines
		}
		s.setScroll(s.scroll[s.page] + n)
		return true
	}
	switch {
	case e.Action == flatte.MousePress && e.Button == flatte.MouseLeft && e.Target == idBar:
		s.dragBar = true
	case s.dragBar && e.Action == flatte.MouseMotion:
	case s.dragBar:
		s.dragBar = false
		return true
	default:
		return false
	}
	bar := s.rects[idBar]
	s.setScroll(float64(s.scrollBar().OffsetAt(e.Y-bar.Y, bar.H)))
	return true
}
