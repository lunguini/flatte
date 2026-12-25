package window

import (
	"slices"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// renderFrame renders the window's next frame at the view's size: the
// scene with any tooltip, the presentation drawn over it, and the size.
func (st *windowState) renderFrame() (layout.Scene, presentation, CGSize) {
	st.effectiveAppearanceChanged(isDark(st.view))
	b := objc.Send[CGRect](st.view, sel("bounds")).Size
	st.ui.resize(b.Width, b.Height)
	st.ui.setAppearance(st.th.appearance)
	scene := st.ui.render()
	pres := st.ui.presentation()
	st.ui.survive("Draw", func() { scene = st.ui.withTip(scene, pres) })
	return scene, pres, b
}

// showFrame is a refresh's frame: rendered now, then only what changed
// since the frame shown is invalidated and drawn (frameDamage).
func (st *windowState) showFrame() {
	ftrace("showFrame begin")
	scene, pres, size := st.renderFrame()
	ftrace("showFrame rendered")
	scale := objc.Send[float64](st.window, sel("backingScaleFactor"))
	rects, full := st.damage(scene, pres, size, scale)
	switch {
	case full:
		st.view.Send(sel("setNeedsDisplay:"), true)
	case len(rects) == 0: // nothing shows differently
		st.drawn.scene, st.drawn.pres = scene, pres
		st.applyFrame()
		switch {
		case pres.moving: // a fade that shows nothing yet, or nowhere
			st.frameIn(fadeFrame)
		case pres.tipWait > 0:
			st.frameIn(pres.tipWait)
		}
		return
	default:
		for _, r := range rects {
			st.view.Send(sel("setNeedsDisplayInRect:"), rectOf(r))
		}
	}
	st.prepared = &drawnFrame{scene: scene, pres: pres, width: size.Width, height: size.Height}
	st.view.Send(sel("displayIfNeeded"))
	st.prepared = nil
	ftrace("showFrame done (rects %d full %v)", len(rects), full)
}

// drawView is drawRect:. It paints the frame a refresh prepared; asked by
// AppKit alone, a fresh one, unless AppKit repaints a part of the view
// (an exposed strip), which shows the frame already there, so the part
// matches the rest; a newer frame then follows at the next refresh.
func (st *windowState) drawView() {
	ftrace("drawView begin prepared=%v", st.prepared != nil)
	defer ftrace("drawView end")
	size := objc.Send[CGRect](st.view, sel("bounds")).Size
	dirty := rectsBeingDrawn(st.view, size)
	f := st.prepared
	if f == nil || f.width != size.Width || f.height != size.Height {
		if d := st.drawn; dirty != nil && d != nil && d.width == size.Width && d.height == size.Height {
			f = d
			st.requestFrame()
		} else {
			scene, pres, size := st.renderFrame()
			f = &drawnFrame{scene: scene, pres: pres, width: size.Width, height: size.Height}
		}
	}
	ctx := uintptr(class("NSGraphicsContext").Send(sel("currentContext")).Send(sel("CGContext")))
	scale := objc.Send[float64](st.window, sel("backingScaleFactor"))
	style := st.ui.frameCursorStyle()
	p := &painter{ctx: ctx, m: st.m, th: st.th, marked: st.marked, scale: scale, glass: st.glass, cellCaret: style, dirty: dirty, presentation: f.pres}
	st.ui.survive("Draw", func() { p.draw(f.scene, f.width, f.height) })
	switch {
	case p.moving:
		st.frameIn(fadeFrame)
	case len(p.animated) > 0:
		st.frameIn(animateFrame)
	case p.tipWait > 0:
		st.frameIn(p.tipWait) // a resting pointer's tooltip is due
	}
	st.afterPaint(p, f, style)
}

// damage is what to repaint to show scene over the frame drawn: a panic
// finding it (reported as "Draw") repaints everything.
func (st *windowState) damage(scene layout.Scene, pres presentation, size CGSize, scale float64) (rects []layout.PointRect, full bool) {
	full = true
	st.ui.survive("Draw", func() { rects, full = damageOf(st.drawn, scene, pres, size.Width, size.Height, scale, st.marked) })
	return rects, full
}

// damageOf is frameDamage, a seam for tests.
var damageOf = frameDamage

// afterPaint is what drawView does once the frame is painted: the carets
// over it, what the window now shows, and what the frame asks of the
// window. Each part runs under survive, so a panic in one reaches
// App.Panic ("Draw") and the app keeps running.
func (st *windowState) afterPaint(p *painter, f *drawnFrame, style *flatte.CursorStyle) {
	st.ui.survive("Draw", func() { st.paintCarets(p, f, style) })
	carets := slices.Clone(p.extra)
	if p.caretOK {
		carets = append(carets, p.caret)
	}
	st.drawn = &drawnFrame{scene: f.scene, pres: f.pres, width: f.width, height: f.height, marked: st.marked, carets: carets, animated: p.animated}
	st.ui.survive("Draw", st.accessFrameDrawn)
	st.applyFrame()
}

// paintCarets places and paints the frame cursor and the carets, and keeps
// them for the next frame's blink.
func (st *windowState) paintCarets(p *painter, f *drawnFrame, style *flatte.CursorStyle) {
	if c := st.ui.frameCursor(); c != nil {
		p.clip = layout.PointRect{W: f.width, H: f.height}
		p.caretAt(float64(c.X)*st.m.Column, float64(c.Y)*st.m.Line, st.m.Line, st.th.font(fontKey{mono: true}))
		p.coverCaret()
	}
	if p.caretOK || len(p.extra) > 0 {
		now := time.Now()
		if !st.caretOK || p.caret != st.caret || !slices.Equal(p.extra, st.extra) {
			st.caretMoved = now // a moved caret shows at once
		}
		if style != nil && !style.Blink {
			p.paintCaret() // steady
		} else {
			if caretOn(now.Sub(st.caretMoved)) {
				p.paintCaret()
			}
			st.blinkIn(caretBlink - now.Sub(st.caretMoved)%caretBlink)
		}
	}
	st.caret, st.caretOK, st.extra = p.caret, p.caretOK, p.extra
}

// applyFrame applies what the last frame asks of the window besides its
// pixels, under survive.
func (st *windowState) applyFrame() { st.ui.survive("Draw", st.applyFrameNow) }

// applyFrameNow is applyFrame: title, pointer, translucency, appearance.
func (st *windowState) applyFrameNow() {
	st.setTitle(st.ui.frameTitle())
	st.followPointer() // whatever reset it or moved under it since
	if level := windowGlass(st.ui.frameTranslucency(), st.always); level != st.glass {
		post(func() { st.setTranslucent(level) }) // not while drawing
	}
	if a := st.ui.frameAppearance(); st.follow && a != st.asked {
		st.asked = a
		post(func() { st.fixAppearance(a) })
	}
}

// rectsBeingDrawn is the part of view drawRect: is repainting, in its
// coordinates; nil when that is all of a view of size.
func rectsBeingDrawn(view objc.ID, size CGSize) []layout.PointRect {
	var rects *CGRect
	var n int
	view.Send(sel("getRectsBeingDrawn:count:"), unsafe.Pointer(&rects), unsafe.Pointer(&n))
	if rects == nil || n <= 0 {
		return nil
	}
	out := make([]layout.PointRect, n)
	for i, r := range unsafe.Slice(rects, n) {
		out[i] = layout.PointRect{X: r.Origin.X, Y: r.Origin.Y, W: r.Size.Width, H: r.Size.Height}
		if contains(out[i], layout.PointRect{W: size.Width, H: size.Height}) {
			return nil
		}
	}
	return out
}
