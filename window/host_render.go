package window

import (
	"maps"
	"slices"

	"github.com/charmbracelet/colorprofile"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// followTheme restyles the backend when the theme in effect changed (a
// frame set Frame.Theme). New cell sizes reach the app as a ResizeEvent
// after this render, as a window resize would; a grid face's new cell in
// this render's LayoutEvent (LayoutEvent.Faces).
func (h *host) followTheme() {
	v := h.session.ThemeVersion()
	if v == h.themeVersion {
		return
	}
	h.themeVersion = v
	if h.restyle == nil {
		return
	}
	old := h.metrics
	h.metrics = h.restyle(h.session.Theme(true))
	if old.Column == h.metrics.Column && old.Line == h.metrics.Line {
		return
	}
	h.post(func() {
		for _, s := range append([]*surface{h.surface}, slices.Collect(maps.Values(h.open))...) {
			s.width = -1 // the next resize delivers the new cell size
			s.invalidate()
		}
	})
}

// render produces the scene to draw, settling layout first: while the
// solved rects (in cells) differ from the last delivered, deliver them as a
// LayoutEvent and render again, at most maxLayoutPasses times.
func (s *surface) render() layout.Scene {
	h := s.h
	s.flushWheel()
	for pass := 0; ; pass++ {
		frame := s.view()
		h.followTheme()
		s.title = frame.Title
		s.translucency = frame.TranslucencyLevel()
		s.asked = frame.Appearance
		s.cursorStyle = frame.CursorStyle
		s.pointer = frame.Pointer
		s.cursor = nil
		root := frame.Root
		if root == nil {
			// A string frame shows as a cell grid, with its cursor.
			root = layout.Text{String: frame.Content}
			s.cursor = frame.Cursor
		}
		m := h.metrics
		m.Access = h.access
		laid := h.survive("Layout", func() { s.scene = layout.LayoutScene(root, s.width, s.height, m) })
		s.dirty = false
		if !laid { // the last scene stays
			return s.scene
		}
		h.syncMenus()
		// A selection lasts while its label does.
		if sel := s.pres.sel; sel.ok {
			if op, ok := opAt[layout.TextOp](s.scene, sel.op); !ok || !op.Selectable || op.Text != sel.text {
				s.pres.sel, s.selecting = textSel{}, false
			}
		}
		if frame.Root == nil || pass == maxLayoutPasses {
			return s.scene
		}
		rects := make(map[string]layout.Rect, len(s.scene.Rects))
		for id, r := range s.scene.Rects {
			rects[id] = r.Cells(h.metrics)
		}
		faces := h.faces()
		size := layout.PointRect{W: s.width, H: s.height}
		if maps.Equal(rects, s.delivered) && maps.Equal(s.scene.Rects, s.deliveredPoints) && maps.Equal(faces, s.deliveredFaces) && s.deliveredTheme == h.themeVersion && size == s.deliveredSize {
			return s.scene
		}
		s.delivered = rects
		s.deliveredPoints = maps.Clone(s.scene.Rects)
		s.deliveredFaces, s.deliveredTheme, s.deliveredSize = faces, h.themeVersion, size
		ev := flatte.LayoutEvent{Frame: layout.Rect{W: h.cols(s.width), H: h.lines(s.height)}, FramePoints: size, Rects: maps.Clone(rects), PointRects: maps.Clone(s.deliveredPoints), Line: h.metrics.Line, Faces: maps.Clone(faces), Window: s.id, MeasureProse: h.metrics.MeasureProse}
		step := h.session.Step(flatte.StepInput{Events: []flatte.Event{ev}})
		h.state = h.session.State()
		if step.Quit {
			h.quitting = true
			h.stop()
			return s.scene
		}
	}
}

// faces is every grid face's cell under the metrics in use.
func (h *host) faces() map[layout.Face]layout.CellSize {
	return map[layout.Face]layout.CellSize{
		layout.FaceCode:     h.metrics.Cell(layout.FaceCode),
		layout.FaceTerminal: h.metrics.Cell(layout.FaceTerminal),
	}
}

func (s *surface) view() flatte.Frame {
	return s.h.session.Step(flatte.StepInput{FrameDue: true, RenderContext: flatte.RenderContext{
		Width: s.h.cols(s.width), Height: s.h.lines(s.height), ColorProfile: colorprofile.TrueColor,
		Window: s.id, Graphical: true, FullScreen: s.fullScreen, Capabilities: s.h.state.Capabilities, Appearance: s.appearance,
	}}).Frame
}

// frameTitle is the last rendered frame's title.
func (s *surface) setAppearance(a flatte.Appearance) {
	changed := s.appearance != a
	s.appearance = a
	if changed && s.id == "" && s.h.started {
		s.h.handle(flatte.AppearanceEvent{Appearance: a})
	}
}

func (s *surface) frameTitle() string { return s.title }

// frameTranslucency reports the last frame's TranslucencyLevel.
func (s *surface) frameTranslucency() float64 { return s.translucency }

// frameAppearance reports the last frame's Appearance.
func (s *surface) frameAppearance() flatte.Appearance { return s.asked }

// frameCursorStyle reports the last frame's CursorStyle.
func (s *surface) frameCursorStyle() *flatte.CursorStyle { return s.cursorStyle }

// frameCursor is the last rendered string frame's cursor, in cells.
func (s *surface) frameCursor() *flatte.Cursor { return s.cursor }
