package window

import (
	"maps"
	"math"
	"reflect"

	"github.com/lunguini/flatte/flatui/layout"
)

// Partial repaint. A frame repaints only what changed since the last one
// drawn: the scenes are compared op for op (same paint order, same count),
// and each op that differs damages its place in both frames, within its
// clip. The view then invalidates those rects alone; AppKit keeps the rest
// of the layer's pixels. What the scene does not carry (theme, appearance,
// hover fades, selection, tooltips, input-method text, animations) asks for
// a full repaint where it changes (windowState.damage).

// damagePad is the room around a changed op's rect that it may paint
// outside it: focus rings, strokes, shadows.
const damagePad = 6.0

// maxDamageRects is how many rects are invalidated one by one; more are
// merged into their bounds.
const maxDamageRects = 12

// fullDamageShare is the share of the window past which damage is painted
// as a full repaint: clipping to many rects then saves nothing.
const fullDamageShare = 0.95

// sceneDamage is the rects of frame (the view's bounds) that changed from
// old to cur; full when the scenes cannot be matched op for op, or most of
// the window changed.
func sceneDamage(old, cur layout.Scene, frame layout.PointRect) (rects []layout.PointRect, full bool) {
	if len(old.Ops) != len(cur.Ops) {
		return nil, true
	}
	for i, op := range cur.Ops {
		if sameOp(old.Ops[i], op) {
			continue
		}
		for _, r := range []layout.PointRect{opBounds(old.Ops[i]), opBounds(op)} {
			if r = intersect(r, frame); r.W > 0 && r.H > 0 {
				rects = addDamage(rects, r)
			}
		}
	}
	if len(rects) > maxDamageRects {
		rects = []layout.PointRect{boundsOf(rects)}
	}
	area := 0.0
	for _, r := range rects {
		area += r.W * r.H
	}
	if area > fullDamageShare*frame.W*frame.H {
		return nil, true
	}
	return rects, false
}

// addDamage adds r to rects, merging it into one it overlaps.
func addDamage(rects []layout.PointRect, r layout.PointRect) []layout.PointRect {
	for i, d := range rects {
		if in := intersect(d, r); in.W > 0 && in.H > 0 || contains(d, r) {
			rects[i] = boundsOf([]layout.PointRect{d, r})
			return rects
		}
	}
	return append(rects, r)
}

func contains(a, b layout.PointRect) bool {
	return a.X <= b.X && a.Y <= b.Y && a.X+a.W >= b.X+b.W && a.Y+a.H >= b.Y+b.H
}

// boundsOf is the smallest rect holding all of rects.
func boundsOf(rects []layout.PointRect) layout.PointRect {
	b := rects[0]
	for _, r := range rects[1:] {
		x0, y0 := min(b.X, r.X), min(b.Y, r.Y)
		x1, y1 := max(b.X+b.W, r.X+r.W), max(b.Y+b.H, r.Y+r.H)
		b = layout.PointRect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	}
	return b
}

// grow is r with pad points more on every side.
func grow(r layout.PointRect, pad float64) layout.PointRect {
	return layout.PointRect{X: r.X - pad, Y: r.Y - pad, W: r.W + 2*pad, H: r.H + 2*pad}
}

// opBounds is where op may paint: its rect with room around it, within
// its clip.
func opBounds(op layout.Op) layout.PointRect {
	switch op := op.(type) {
	case layout.BoxOp:
		return intersect(grow(op.Rect, damagePad), op.Clip)
	case layout.TextOp:
		return intersect(grow(op.Rect, damagePad), op.Clip)
	case layout.InputOp:
		return intersect(grow(op.Rect, damagePad), op.Clip)
	case layout.IconOp:
		return intersect(grow(op.Rect, damagePad), op.Clip)
	case layout.ImageOp:
		return intersect(grow(op.Rect, damagePad), op.Clip)
	case layout.MeterOp:
		return intersect(grow(op.Rect, damagePad), op.Clip)
	case layout.ControlOp:
		return intersect(grow(op.Rect, damagePad), op.Clip)
	case layout.ScrollBarOp:
		return intersect(grow(op.Rect, damagePad), op.Clip)
	case layout.CellsOp:
		return intersect(grow(op.Rect, damagePad), op.Clip)
	case layout.CaretOp:
		return intersect(grow(op.Cell, damagePad), op.Clip)
	case layout.LayerOp:
		return grow(op.Rect, damagePad)
	}
	return layout.PointRect{X: -1e9, Y: -1e9, W: 2e9, H: 2e9} // unknown: everything
}

// sameOp reports whether a and b paint the same: their fields equal, the
// cells' caret and line scale and a text's runs by value. Ops == cannot
// compare (an image of a type holding a slice) count as different.
func sameOp(a, b layout.Op) (same bool) {
	switch a := a.(type) {
	case layout.CellsOp:
		b, ok := b.(layout.CellsOp)
		if !ok || (a.Caret == nil) != (b.Caret == nil) || a.Caret != nil && *a.Caret != *b.Caret || !reflect.DeepEqual(a.Scale, b.Scale) {
			return false
		}
		a.Caret, b.Caret, a.Scale, b.Scale = nil, nil, nil, nil
		return a == b
	case layout.TextOp:
		b, ok := b.(layout.TextOp)
		return ok && reflect.DeepEqual(a, b) // Runs make it incomparable
	}
	return equalOps(a, b)
}

// equalOps is a == b, false where == would panic.
func equalOps(a, b any) (same bool) {
	defer func() {
		if recover() != nil {
			same = false
		}
	}()
	return a == b
}

// drawnFrame is what a view last drew: its scene, the host's presentation
// over it, its size, input-method text and carets, and whether something
// in it was animating.
type drawnFrame struct {
	scene         layout.Scene
	pres          presentation
	width, height float64
	marked        string
	carets        []CGRect
	animated      bool
}

// frameDamage is what to repaint to show scene with pres (width×height,
// marked input-method text) over last (nil: nothing drawn yet): full when
// anything the scene does not carry changed, else the changed ops and the
// carets' places (they blink), on whole device pixels at scale (a clip
// through a pixel would blend the old frame into the new one there).
func frameDamage(last *drawnFrame, scene layout.Scene, pres presentation, width, height, scale float64, marked string) (rects []layout.PointRect, full bool) {
	if last == nil || last.animated || pres.moving || last.width != width || last.height != height || last.marked != marked || !samePresentation(last.pres, pres) {
		return nil, true
	}
	frame := layout.PointRect{W: width, H: height}
	if rects, full = sceneDamage(last.scene, scene, frame); full {
		return nil, true
	}
	for _, c := range last.carets {
		if r := intersect(grow(layout.PointRect{X: c.Origin.X, Y: c.Origin.Y, W: c.Size.Width, H: c.Size.Height}, caretReach), frame); r.W > 0 && r.H > 0 {
			rects = addDamage(rects, r)
		}
	}
	for i, r := range rects {
		rects[i] = intersect(snapOut(r, scale), frame)
	}
	return rects, false
}

// snapOut is r grown to whole device pixels at scale.
func snapOut(r layout.PointRect, scale float64) layout.PointRect {
	if !(scale > 0) {
		scale = 1
	}
	x0, y0 := math.Floor(r.X*scale)/scale, math.Floor(r.Y*scale)/scale
	x1, y1 := math.Ceil((r.X+r.W)*scale)/scale, math.Ceil((r.Y+r.H)*scale)/scale
	return layout.PointRect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// samePresentation reports whether a and b draw the same over a scene:
// hover and press levels, selection, a scrolling label, a tooltip.
func samePresentation(a, b presentation) bool {
	return a.hovered == b.hovered && a.pressed == b.pressed && a.sel == b.sel && a.scroll == b.scroll &&
		a.tip == b.tip && a.tipX == b.tipX && a.tipY == b.tipY &&
		maps.Equal(a.hovers, b.hovers) && maps.Equal(a.presses, b.presses)
}
