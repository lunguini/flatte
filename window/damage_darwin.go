package window

import (
	"math"
	"reflect"

	"github.com/lunguini/flatte/flatui/layout"
)

// Partial repaint. A frame repaints only what changed since the last one
// drawn: the scenes are compared op for op (same paint order; what is added
// or removed shifts the rest), and each op that differs damages its
// place in both frames, within its clip. The view then invalidates those
// rects alone; AppKit keeps the rest of the layer's pixels. What the host
// draws itself damages the ops that show it: hover and press levels,
// selected text, a scrolling label (presentationDamage), a running animation
// (painter.animated). The rest the scene does not carry (theme, appearance,
// input-method text, the size) asks for a full repaint where it changes.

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
// old to cur; full when most of the window changed.
func sceneDamage(old, cur layout.Scene, frame layout.PointRect) (rects []layout.PointRect, full bool) {
	return settleDamage(opsDamage(nil, old.Ops, cur.Ops, frame), frame)
}

// matchLooks bounds how many pairs of ops opsDamage compares looking for
// where the scenes meet again; past it the rest counts as changed.
const matchLooks = 60000

// opsDamage adds to rects the places of the ops that differ between old and
// cur. Both are walked together; at a difference the nearest pair of equal
// ops further on is found, and what lies before it, in both, is damaged. So a
// popover opened over a button that changed damages the two, not all the ops
// between.
func opsDamage(rects []layout.PointRect, old, cur []layout.Op, frame layout.PointRect) []layout.PointRect {
	looks := 0
	for len(old) > 0 && len(cur) > 0 {
		if sameOp(old[0], cur[0]) {
			old, cur = old[1:], cur[1:]
			continue
		}
		a, b, met := nextMatch(old, cur, &looks)
		if !met {
			break
		}
		rects = damageOps(damageOps(rects, frame, old[:a]...), frame, cur[:b]...)
		old, cur = old[a:], cur[b:]
	}
	return damageOps(damageOps(rects, frame, old...), frame, cur...)
}

// nextMatch is the nearest equal pair, old[a] and cur[b], adding the
// comparisons it takes to looks.
func nextMatch(old, cur []layout.Op, looks *int) (a, b int, met bool) {
	for d := 1; d < len(old)+len(cur)-1; d++ {
		// From the middle out: ops replaced in place come first.
		for i := range d + 1 {
			a = d/2 - i/2
			if i%2 == 1 {
				a = d/2 + (i+1)/2
			}
			b = d - a
			if a < 0 || b < 0 || a >= len(old) || b >= len(cur) {
				continue
			}
			if *looks++; *looks > matchLooks {
				return 0, 0, false
			}
			if sameOp(old[a], cur[b]) {
				return a, b, true
			}
		}
	}
	return 0, 0, false
}

// damageOps adds where ops may paint in frame to rects.
func damageOps(rects []layout.PointRect, frame layout.PointRect, ops ...layout.Op) []layout.PointRect {
	for _, op := range ops {
		if r := intersect(opBounds(op), frame); r.W > 0 && r.H > 0 {
			rects = addDamage(rects, r)
		}
	}
	return rects
}

// settleDamage is rects as they are invalidated: merged when they are many;
// full when they are most of the window.
func settleDamage(rects []layout.PointRect, frame layout.PointRect) (settled []layout.PointRect, full bool) {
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

// presentationDamage adds to rects the ops that presentations a, over the
// scene old, and b, over cur, draw differently. An op that itself changed is
// damaged already, so the pointer's are looked for in cur alone.
func presentationDamage(rects []layout.PointRect, a, b presentation, old, cur layout.Scene, frame layout.PointRect) []layout.PointRect {
	changed := map[string]bool{}
	differ := func(a, b map[string]float64) {
		for id, l := range a {
			if b[id] != l {
				changed[id] = true
			}
		}
		for id, l := range b {
			if a[id] != l {
				changed[id] = true
			}
		}
	}
	differ(a.hovers, b.hovers)
	differ(a.presses, b.presses)
	for _, ids := range [][2]string{{a.hovered, b.hovered}, {a.pressed, b.pressed}} {
		if ids[0] != ids[1] {
			changed[ids[0]], changed[ids[1]] = true, true
		}
	}
	delete(changed, "")
	if len(changed) > 0 {
		for _, op := range cur.Ops {
			if showsPointer(op, changed) {
				rects = damageOps(rects, frame, op)
			}
		}
	}
	// A selection and a scrolling label are found by where they are, so they
	// are drawn again wherever they were and are.
	for _, at := range []struct {
		sel   textSel
		scene layout.Scene
	}{{a.sel, old}, {b.sel, cur}} {
		if at.sel.ok && at.sel.op >= 0 && at.sel.op < len(at.scene.Ops) {
			rects = damageOps(rects, frame, at.scene.Ops[at.sel.op])
		}
	}
	if a.scroll != b.scroll {
		for _, s := range []textScroll{a.scroll, b.scroll} {
			if r := intersect(grow(s.rect, damagePad), frame); s.text != "" && r.W > 0 && r.H > 0 {
				rects = addDamage(rects, r)
			}
		}
	}
	return rects
}

// showsPointer reports whether op draws the pointer over it, or a press on
// it, for one of ids.
func showsPointer(op layout.Op, ids map[string]bool) bool {
	switch op := op.(type) {
	case layout.BoxOp:
		return ids[op.ID] && (op.Box.Hover != nil || op.Box.Interactive)
	case layout.TextOp:
		return ids[op.ID] && op.HoverFg != nil
	case layout.ControlOp:
		return ids[op.ID]
	case layout.InputOp:
		return ids[op.ID] || ids[clearHoverID(op.ID)]
	}
	return false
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
		r := op.Rect
		if op.Field.W > 0 && op.Field.H > 0 { // its frame, around the text's rect
			r = boundsOf([]layout.PointRect{r, op.Field})
		}
		return intersect(grow(r, damagePad), op.Clip)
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
		if !ok || a.Rect != b.Rect || a.Content != b.Content || (a.Caret == nil) != (b.Caret == nil) || a.Caret != nil && *a.Caret != *b.Caret || !reflect.DeepEqual(a.Scale, b.Scale) {
			return false
		}
		a.Caret, b.Caret, a.Scale, b.Scale = nil, nil, nil, nil
		return a == b
	case layout.TextOp:
		b, ok := b.(layout.TextOp)
		return ok && a.Rect == b.Rect && a.Text == b.Text && reflect.DeepEqual(a, b) // Runs make it incomparable
	case layout.BoxOp:
		if b, ok := b.(layout.BoxOp); !ok || a.Rect != b.Rect {
			return false // before the fields that take longer
		}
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
// over it, its size, input-method text and carets, and where something in it
// was animating.
type drawnFrame struct {
	scene         layout.Scene
	pres          presentation
	width, height float64
	marked        string
	carets        []CGRect
	animated      []layout.PointRect
}

// frameDamage is what to repaint to show scene with pres (width×height,
// marked input-method text) over last (nil: nothing drawn yet): full when
// anything that has no place of its own changed, else the changed ops, the
// ones the pointer or an animation changes, and the carets' places (they
// blink), on whole device pixels at scale (a clip through a pixel would blend
// the old frame into the new one there).
func frameDamage(last *drawnFrame, scene layout.Scene, pres presentation, width, height, scale float64, marked string) (rects []layout.PointRect, full bool) {
	if last == nil || last.width != width || last.height != height || last.marked != marked {
		return nil, true
	}
	frame := layout.PointRect{W: width, H: height}
	rects = opsDamage(nil, last.scene.Ops, scene.Ops, frame)
	rects = presentationDamage(rects, last.pres, pres, last.scene, scene, frame)
	for _, r := range last.animated {
		if r = intersect(r, frame); r.W > 0 && r.H > 0 {
			rects = addDamage(rects, r)
		}
	}
	if rects, full = settleDamage(rects, frame); full {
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

// snapIn is the whole device pixels at scale within r.
func snapIn(r layout.PointRect, scale float64) layout.PointRect {
	x0, y0 := math.Ceil(r.X*scale)/scale, math.Ceil(r.Y*scale)/scale
	x1, y1 := math.Floor((r.X+r.W)*scale)/scale, math.Floor((r.Y+r.H)*scale)/scale
	return layout.PointRect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}
