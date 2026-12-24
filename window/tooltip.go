package window

import (
	"math"
	"time"

	"github.com/lunguini/flatte/flatui/layout"
)

// tipDelay is how long the pointer rests on a node before its tooltip
// shows, about AppKit's own delay.
const tipDelay = 600 * time.Millisecond

// tipState is the tooltip under the pointer: its text, where the pointer
// came to it, and since when. off hides it after a press.
type tipState struct {
	text  string
	x, y  float64
	since time.Time
	off   bool
	whole layout.TextOp // a cut-off text shown whole in its place, at once (TextOp.ShowWhole)
}

// shown reports whether the tooltip is drawn at now.
func (t tipState) shown(now time.Time) bool {
	return t.text != "" && !t.off && (t.whole.ShowWhole || now.Sub(t.since) >= tipDelay)
}

// Tooltip placement, in points: below the pointer (clear of the arrow),
// or above it when there is no room, and this far inside the window.
const (
	tipBelow  = 18
	tipAbove  = 6
	tipMargin = 4
	// tipMaxW is the widest a tooltip's text runs before it wraps: about
	// 45 characters of meta text, a calm line to read at a glance.
	tipMaxW = 280
)

// withTip is scene with p's tooltip drawn over it: a raised bubble near
// the pointer, laid out with the window's metrics so both painters draw it
// from the design's surfaces. The scene the app's hits are tested on is
// left as it is.
func (s *surface) withTip(scene layout.Scene, p presentation) layout.Scene {
	if p.tip == "" || s.width <= 0 || s.height <= 0 {
		return scene
	}
	m := s.h.metrics
	// The text stands the menu inset in from the top and bottom and a
	// step from the sides (the design's tokens, so density restyles it):
	// a little wider than tall around it, as a control's label is.
	padY, padX := tokenOr(m.Sizes.MenuInset, 6), tokenOr(m.Step, 8)
	style, widest := layout.TextStyle{Role: layout.TextMeta}, float64(tipMaxW)
	if p.tipWhole.ShowWhole { // as its text is set, on one line where it can be
		style, widest = p.tipWhole.Style, s.width
	}
	bubble := func(w float64) layout.Col {
		edge := layout.Col{NodeBase: layout.NodeBase{H: layout.Points(int(math.Round(padY))), NoPadding: true}}
		side := layout.Col{NodeBase: layout.NodeBase{W: layout.Points(int(math.Round(padX))), NoPadding: true}}
		text := layout.Label{NodeBase: layout.NodeBase{W: layout.Points(int(math.Ceil(w)))}, Text: p.tip, Style: style, Wrap: true}
		return layout.Col{
			NodeBase: layout.NodeBase{ID: "tip", NoPadding: true, Box: layout.Box{Border: layout.BorderRounded, Fill: layout.FillRaised}},
			Children: []layout.Node{edge, layout.Row{NodeBase: layout.NodeBase{NoPadding: true}, Children: []layout.Node{side, text, side}}, edge},
		}
	}
	// Measure the bubble at the text's width (bounded), then place it.
	w, _ := tipTextSize(m, p.tip)
	if p.tipWhole.ShowWhole {
		w = s.textWidth(layout.TextOp{Text: p.tip, Style: style})
	}
	w = max(min(w, widest, s.width-2*tipMargin-2*padX), 0)
	probe := layout.LayoutScene(layout.Row{Align: layout.AlignStart, Children: []layout.Node{bubble(w)}}, s.width, s.height, m)
	r := probe.Rects["tip"]
	x := min(max(p.tipX, tipMargin), s.width-r.W-tipMargin)
	y := p.tipY + tipBelow
	if y+r.H > s.height-tipMargin {
		y = p.tipY - tipAbove - r.H
	}
	if t := p.tipWhole; t.ShowWhole { // over its own place, the text where it was within its hairline
		x = min(max(t.Rect.X-padX-1, tipMargin), s.width-r.W-tipMargin)
		y = min(t.Rect.Y+(t.Rect.H-r.H)/2, s.height-tipMargin-r.H)
	}
	y = max(y, tipMargin)
	x = max(x, 0)
	// A layer of its own at the place, so it is drawn as popovers are:
	// raised, its edge a hairline and its shadow the elevation.
	tip := bubble(w)
	tip.Overlay = true
	tip.At = &layout.Point{X: math.Round(x) / m.Column, Y: math.Round(y) / m.Line}
	placed := layout.LayoutScene(layout.Col{Children: []layout.Node{tip}}, s.width, s.height, m)
	out := scene
	out.Ops = append(append([]layout.Op(nil), scene.Ops...), placed.Ops...)
	return out
}

// tokenOr is v, or or when the metrics have none.
func tokenOr(v, or float64) float64 {
	if v > 0 {
		return v
	}
	return or
}

// tipTextSize is the tooltip text's natural size in the window's metrics.
func tipTextSize(m layout.Metrics, text string) (float64, float64) { //nolint:unparam // width and height: a size
	if m.MeasureText != nil {
		return m.MeasureText(text, layout.TextStyle{Role: layout.TextMeta}, 0)
	}
	return float64(len([]rune(text))) * m.Column, m.Line
}
