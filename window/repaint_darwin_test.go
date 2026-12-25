package window

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"reflect"
	"testing"
	"time"
	"unsafe"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/internal/sessionaccess"
	ds "github.com/lunguini/flatte/theme"
)

// What a window shows is painted a part at a time: what frameDamage leaves
// out keeps its old pixels. These tests hold it to a whole repaint, so
// something drawn that does not say where it changed is found here and not as
// a stale patch on a screen. They draw into bitmaps: no window, no display.

// repaintApp is one of everything a window draws.
type repaintApp struct {
	theme    *ds.Theme
	popover  bool
	working  int // a changing row, under the popover too
	rows     int // rows in the list
	top      float64
	typed    string
	focused  bool
	checked  bool
	slider   float64
	spinning bool
	line     int // the caret's line in the code
}

func (s *repaintApp) view(rc flatte.RenderContext) flatte.Frame {
	fill := layout.NodeBase{W: layout.Grow(1)}
	list := make([]layout.Node, 0, s.rows)
	for i := range s.rows {
		title := fmt.Sprintf("row %d", i)
		if i == 1 {
			title = fmt.Sprintf("working, step %d", s.working)
		}
		list = append(list, kit.ListRow{ID: fmt.Sprintf("row%d", i), Title: title, Icon: layout.IconFile, Selected: i == 2, Active: s.focused}.Layout())
	}
	pane := func(id string, w layout.Size, kids ...layout.Node) layout.Node {
		return layout.Col{NodeBase: layout.NodeBase{ID: id, W: w, H: layout.Grow(1), Pad: 1, Gap: 1, Box: layout.Box{Round: true, Fill: layout.FillSurface}}, Children: kids}
	}
	hover := layout.NodeBase{ID: "hover", W: layout.Grow(1), H: layout.Fixed(1), Box: layout.Box{Round: true, Hover: color.NRGBA{90, 160, 240, 120}}}
	code := ""
	for i := range 6 {
		code += fmt.Sprintf("\x1b[38;2;198;120;221mfunc\x1b[0m line%d() { \x1b[48;2;60;60;20mreturn\x1b[0m }\n", i)
	}
	kids := []layout.Node{
		pane("side", layout.Fixed(24),
			kit.ListRow{ID: "cut", Title: "a title far too long for the side it is in", ShowWhole: true}.Layout(),
			layout.Label{NodeBase: layout.NodeBase{ID: "marquee", W: layout.Grow(1)}, Text: "a label cut off that scrolls to its end under the pointer", Truncate: true},
			layout.Scroll{NodeBase: layout.NodeBase{ID: "list", W: layout.Grow(1), H: layout.Grow(1)}, OffsetPoints: s.top, Child: layout.Col{NodeBase: fill, Children: list}},
		),
		pane("page", layout.Grow(1),
			layout.Row{NodeBase: layout.NodeBase{Gap: 1}, Align: layout.AlignCenter, Children: []layout.Node{
				layout.Button{NodeBase: layout.NodeBase{ID: "button", Tooltip: "What the button does"}, Label: "Press"},
				layout.Button{NodeBase: layout.NodeBase{ID: "main"}, Label: "Go", Default: true},
				layout.Toggle{NodeBase: layout.NodeBase{ID: "toggle"}, Kind: layout.ToggleSwitch, Checked: s.checked},
				layout.Slider{NodeBase: layout.NodeBase{ID: "slider", W: layout.Fixed(12)}, Value: s.slider},
				layout.Icon{Name: layout.IconEqualizer, Text: "~", Animate: s.spinning},
			}},
			layout.Input{NodeBase: layout.NodeBase{ID: "field", W: layout.Fixed(24)}, Value: s.typed, Caret: len(s.typed), Placeholder: "Type", Focused: s.focused, Clearable: true},
			layout.Label{NodeBase: layout.NodeBase{ID: "words"}, Text: "words to drag a selection over", Selectable: true},
			layout.Row{NodeBase: hover, Children: []layout.Node{layout.Label{Text: "a row with a color of its own"}}},
			layout.Col{NodeBase: layout.NodeBase{ID: "card", W: layout.Grow(1), H: layout.Grow(1), Pad: 1, Box: layout.Box{Round: true, Fill: layout.FillTint}}, Children: []layout.Node{
				layout.Text{NodeBase: layout.NodeBase{ID: "code", W: layout.Grow(1), H: layout.Grow(1)}, String: code, Caret: &layout.Caret{X: 5, Y: s.line}},
			}},
		),
	}
	if s.popover {
		kids = append(kids, kit.Popover{ID: "popover", Anchor: "button", Width: layout.Fixed(26), Rows: []kit.ListRow{
			{ID: "pick0", Title: "first", Selected: true, Active: true}, {ID: "pick1", Title: fmt.Sprintf("step %d", s.working)}, {ID: "pick2", Title: "third"},
		}}.Layout())
	}
	return flatte.Frame{Theme: s.theme, Root: layout.Row{NodeBase: layout.NodeBase{W: layout.Fixed(rc.Width), H: layout.Fixed(rc.Height), Gap: 1}, Children: kids}}
}

// repaintWalk shows one window's frames twice over: a part at a time as the
// window does, and whole.
type repaintWalk struct {
	t           *testing.T
	r           *snapshotRenderer
	s           *repaintApp
	now         time.Time
	part, whole uintptr // the bitmaps
	pw, ph      int
	last        *drawnFrame
	version     uint64
	step        string
	frames      int
	partial     int // frames painted in part
	caret       bool
	saw         map[string]bool // what the walk had on screen
}

func newRepaintWalk(t *testing.T, scale float64) *repaintWalk {
	t.Helper()
	s := &repaintApp{rows: 12, slider: 0.3}
	dark := Dark()
	r, err := newSnapshotRenderer(flatte.App[repaintApp]{State: s, View: (*repaintApp).view}, Options{Width: 84, Height: 26, Theme: &dark}, scale)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.close)
	sessionaccess.SetPreciseScrolling(r.host.session, true)
	w := &repaintWalk{t: t, r: r, s: s, now: time.Unix(1000, 0), saw: map[string]bool{}}
	r.host.clock = func() time.Time { return w.now }
	r.host.text = windowText{th: func() theme { return r.state.th }}
	w.bitmaps()
	return w
}

func (w *repaintWalk) bitmaps() {
	w.pw, w.ph = int(math.Ceil(w.r.width*w.r.scale)), int(math.Ceil(w.r.height*w.r.scale))
	w.part, w.whole = newFlippedBitmap(w.t, w.pw, w.ph, w.r.scale), newFlippedBitmap(w.t, w.pw, w.ph, w.r.scale)
}

// frame shows the next frame, d later, both ways and compares them.
func (w *repaintWalk) frame(d time.Duration) {
	w.t.Helper()
	w.now = w.now.Add(d)
	w.frames++
	w.caret = w.frames/3%2 == 0 // it blinks
	s, st := w.r.host.surface, w.r.state
	s.dirty = true
	scene := w.r.render()
	pres := s.presentation()
	scene = s.withTip(scene, pres)
	if v := w.r.host.themeVersion; v != w.version { // as a restyled window forgets its frame
		w.last, w.version = nil, v
	}
	width, height := float64(w.pw)/w.r.scale, float64(w.ph)/w.r.scale
	paint := func(ctx uintptr, dirty []layout.PointRect, full bool) (*painter, []CGRect) {
		p := &painter{ctx: ctx, m: st.m, th: st.th, scale: w.r.scale, presentation: pres}
		return p, paintFrame(p, scene, width, height, dirty, full, w.caret)
	}
	dirty, full := frameDamage(w.last, scene, pres, width, height, w.r.scale, "")
	if !full {
		w.partial++
	}
	if full || len(dirty) > 0 {
		p, carets := paint(w.part, dirty, full)
		w.last = &drawnFrame{scene: scene, pres: pres, width: width, height: height, carets: carets, animated: p.animated}
	} else {
		w.last.scene, w.last.pres = scene, pres
	}
	p, carets := paint(w.whole, nil, true)
	w.look(p, carets)
	w.compare(dirty, full)
}

// look notes what the frame shows.
func (w *repaintWalk) look(p *painter, carets []CGRect) {
	for what, shown := range map[string]bool{
		"a fade": p.moving, "a hover": len(p.hovers) > 0, "a press": len(p.presses) > 0, "a selection": p.sel.ok && p.sel.from != p.sel.to,
		"a tooltip": p.tip != "" && !p.tipWhole.ShowWhole, "a title shown whole": p.tipWhole.ShowWhole, "an animation": len(p.animated) > 0,
		"a caret": len(carets) > 0 && w.caret, "a popover": w.s.popover, "a scrolling label": p.scroll.text != "",
	} {
		w.saw[what] = w.saw[what] || shown
	}
}

// compare fails when the two bitmaps differ by more than a clip's rounding: a
// curve's edge cut by the rects repainted comes out 1/255 off now and then.
func (w *repaintWalk) compare(dirty []layout.PointRect, full bool) {
	w.t.Helper()
	stride := int(cgBitmapContextGetBytesPer(w.part))
	a := unsafe.Slice((*byte)(cgBitmapContextGetData(w.part)), stride*w.ph)
	b := unsafe.Slice((*byte)(cgBitmapContextGetData(w.whole)), stride*w.ph)
	if bytes.Equal(a, b) {
		return
	}
	n, worst, x0, y0, x1, y1 := 0, 0, w.pw, w.ph, 0, 0
	for i := range a {
		d := int(a[i]) - int(b[i])
		if d = max(d, -d); d > 1 {
			n, worst = n+1, max(worst, d)
			x, y := i%stride/4, i/stride
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	if n > 0 {
		at := func(v int) float64 { return float64(v) / w.r.scale }
		w.t.Fatalf("%s, frame %d at %vx: %d bytes are stale, by %d at most, at points (%v,%v)-(%v,%v); repainted %v (all: %v)",
			w.step, w.frames, w.r.scale, n, worst, at(x0), at(y0), at(x1+1), at(y1+1), dirty, full)
	}
}

func (w *repaintWalk) at(id string) (x, y float64) {
	w.t.Helper()
	r, ok := w.r.host.scene.Rects[id]
	if !ok {
		w.t.Fatalf("%s: no %q on screen", w.step, id)
	}
	return r.X + r.W/2, r.Y + r.H/2
}

func (w *repaintWalk) move(x, y float64) {
	w.r.host.mouse(x, y, flatte.MouseNone, flatte.MouseMotion, 0)
	w.r.host.hover(x, y)
}

// over rests the pointer on id while it fades in.
func (w *repaintWalk) over(id string) {
	w.t.Helper()
	x, y := w.at(id)
	w.move(x, y)
	w.fade()
}

func (w *repaintWalk) fade() {
	w.t.Helper()
	for range 4 {
		w.frame(45 * time.Millisecond)
	}
}

func (w *repaintWalk) press(id string) {
	w.t.Helper()
	x, y := w.at(id)
	w.r.host.mouse(x, y, flatte.MouseLeft, flatte.MousePress, 0)
	w.frame(20 * time.Millisecond)
	w.frame(70 * time.Millisecond)
	w.r.host.mouse(x, y, flatte.MouseLeft, flatte.MouseRelease, 0)
	w.frame(20 * time.Millisecond)
	w.frame(70 * time.Millisecond)
}

// walk goes through what a window shows, frame by frame.
func (w *repaintWalk) walk() {
	t, s := w.t, w.s
	do := func(step string, f func()) {
		t.Helper()
		w.step = step
		f()
	}
	do("first frames", func() { w.frame(0); w.frame(0) })
	do("hovering", func() {
		for _, id := range []string{"row0", "row2", "hover", "button", "main", "toggle", "slider", "field", "row1"} {
			w.over(id)
		}
	})
	do("leaving", func() { w.move(-1, -1); w.fade() })
	do("pressing", func() {
		for _, id := range []string{"button", "main", "toggle", "row3"} {
			w.over(id)
			w.press(id)
		}
		s.checked = true
		w.frame(0)
	})
	do("moving a slider", func() { s.slider = 0.7; w.frame(0) })
	do("typing", func() {
		s.focused = true
		w.frame(0)
		for range 7 {
			s.typed += "a"
			w.frame(16 * time.Millisecond)
		}
	})
	do("a tooltip", func() {
		w.over("button")
		w.frame(tipDelay)
		w.frame(0)
		w.over("hover")
	})
	do("a title shown whole", func() { w.over("cut"); w.over("row3") })
	do("a cut-off label scrolling", func() {
		w.over("marquee")
		for range 4 {
			w.frame(scrollRest / 2)
		}
		w.over("row0")
	})
	do("a selection", func() {
		r := w.r.host.scene.Rects["words"]
		y := r.Y + r.H/2
		w.r.host.mouse(r.X+3, y, flatte.MouseLeft, flatte.MousePress, 0)
		for i := range 4 {
			w.r.host.mouse(r.X+30+float64(i)*25, y, flatte.MouseLeft, flatte.MouseMotion, 0)
			w.frame(16 * time.Millisecond)
		}
		w.r.host.mouse(r.X+20, y, flatte.MouseLeft, flatte.MouseRelease, 0)
		s.rows++ // and rows come in before it, moving it along the list
		w.frame(16 * time.Millisecond)
	})
	do("a popover over a changing row", func() {
		w.over("row1")
		s.popover = true
		for range 3 {
			s.working++
			w.frame(16 * time.Millisecond)
		}
		w.over("pick1")
		w.over("pick2")
		s.popover = false
		s.working++
		w.frame(16 * time.Millisecond)
		w.fade()
	})
	do("scrolling by fractions", func() {
		for _, d := range []float64{0.5, 3.3, 7.25, 11.6, -4.2, 0.1} {
			s.top += d
			w.frame(8 * time.Millisecond)
		}
	})
	do("rows added and removed", func() {
		for _, d := range []int{2, -3, 1, -8, 9} {
			s.rows += d
			s.working++
			w.frame(16 * time.Millisecond)
		}
	})
	do("the code's caret", func() {
		for i := range 5 {
			s.line = i
			w.frame(16 * time.Millisecond)
		}
	})
	do("an animation", func() {
		s.spinning = true
		for range 4 {
			w.frame(animateFrame)
		}
		s.spinning = false
		w.frame(animateFrame)
		w.frame(animateFrame)
	})
	do("a theme", func() {
		accent := ds.Pair{Light: color.NRGBA{200, 90, 40, 255}, Dark: color.NRGBA{220, 120, 60, 255}}
		design := ds.Default().With(ds.Seeds{Accent: &accent})
		s.theme = &design
		w.frame(0)
		w.over("row0")
	})
	do("a resize", func() {
		w.r.width, w.r.height = w.r.width-60.5, w.r.height+40
		w.r.host.resize(w.r.width, w.r.height)
		w.bitmaps()
		w.frame(0)
		w.over("button")
		w.over("row1")
	})
}

func TestPartialRepaintLeavesNothingStale(t *testing.T) {
	for _, scale := range []float64{1, 2} {
		t.Run(fmt.Sprintf("%vx", scale), func(t *testing.T) {
			w := newRepaintWalk(t, scale)
			w.walk()
			// Whole repaints would agree with whole repaints.
			if w.partial < w.frames*9/10 {
				t.Errorf("%d of %d frames painted in part: the walk tests little", w.partial, w.frames)
			}
			for what, shown := range w.saw {
				if !shown {
					t.Errorf("the walk never showed %s", what)
				}
			}
		})
	}
}

// presentationHandled says, for each field of presentation, how a change of it
// reaches the pixels. change makes one that must be repainted; without it, why
// says what else repaints it.
var presentationHandled = map[string]struct {
	change func(p *presentation, label layout.TextOp)
	why    string
}{
	"hovered":  {change: func(p *presentation, _ layout.TextOp) { p.hovered = "button" }},
	"pressed":  {change: func(p *presentation, _ layout.TextOp) { p.pressed = "button" }},
	"hovers":   {change: func(p *presentation, _ layout.TextOp) { p.hovers = map[string]float64{"button": 0.5} }},
	"presses":  {change: func(p *presentation, _ layout.TextOp) { p.presses = map[string]float64{"button": 0.5} }},
	"sel":      {change: func(p *presentation, l layout.TextOp) { p.sel = textSel{op: 1, text: l.Text, to: 3, ok: true} }},
	"scroll":   {change: func(p *presentation, l layout.TextOp) { p.scroll = textScroll{text: l.Text, rect: l.Rect} }},
	"moving":   {why: "only asks for another frame; the levels it moves are hovers and presses"},
	"now":      {why: "moves animations alone, whose places the painter keeps (drawnFrame.animated)"},
	"tip":      {why: "drawn by withTip as ops of the scene"},
	"tipX":     {why: "drawn by withTip as ops of the scene"},
	"tipY":     {why: "drawn by withTip as ops of the scene"},
	"tipWhole": {why: "drawn by withTip as ops of the scene"},
	"tipWait":  {why: "only asks for a later frame"},
}

// A field added to presentation says here how it is repainted.
func TestFrameDamageKnowsEveryPresentationField(t *testing.T) {
	button := layout.ControlOp{ID: "button", Rect: pr(10, 10, 40, 20), Clip: damageFrame}
	label := layout.TextOp{Rect: pr(10, 200, 100, 20), Clip: damageFrame, Text: "label", Selectable: true}
	scene := layout.Scene{Ops: []layout.Op{button, label}}
	fields := map[string]bool{}
	for _, f := range reflect.VisibleFields(reflect.TypeFor[presentation]()) {
		fields[f.Name] = true
		h, ok := presentationHandled[f.Name]
		if !ok {
			t.Errorf("presentation.%s is new: have frameDamage (presentationDamage) repaint what it changes, or draw it as ops, and say which in presentationHandled", f.Name)
			continue
		}
		if h.change == nil {
			if h.why == "" {
				t.Errorf("presentation.%s: neither a change nor a reason", f.Name)
			}
			continue
		}
		var changed presentation
		h.change(&changed, label)
		for name, pres := range map[string][2]presentation{"set": {{}, changed}, "gone": {changed, {}}} {
			last := &drawnFrame{scene: scene, pres: pres[0], width: 400, height: 300}
			if rects, full := frameDamage(last, scene, pres[1], 400, 300, 2, ""); !full && len(rects) == 0 {
				t.Errorf("presentation.%s %s: nothing repainted", f.Name, name)
			}
		}
	}
	for name := range presentationHandled {
		if !fields[name] {
			t.Errorf("presentationHandled has %s, which presentation has not", name)
		}
	}
}
