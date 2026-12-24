//go:build js && wasm

package window

import (
	"context"
	_ "embed"
	"fmt"
	"sync"
	"sync/atomic"
	"syscall/js"
	"testing"
	"time"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/internal/hostconformance"
	ds "github.com/lunguini/flatte/theme"
)

//go:embed testdata/flat-mono.ttf
var canvasTestFont []byte

func TestBrowserWindowSupported(t *testing.T) {
	if !Supported() {
		t.Fatal("Supported() = false on js/wasm, want canvas support")
	}
}

func TestCanvasFontsLoadBeforeCanvasStarts(t *testing.T) {
	doc := js.Global().Get("document")
	if err := loadCanvasFonts(doc, Dark(), [][]byte{canvasTestFont}); err != nil {
		t.Fatalf("loadCanvasFonts: %v", err)
	}
	if got := doc.Get("loadedFonts").Length(); got == 0 {
		t.Fatal("FontFace was not added to document.fonts")
	}
}

type browserAppearanceState struct {
	mu     sync.Mutex
	design ds.Theme
	other  ds.Theme
	seen   []flatte.Appearance
	events []flatte.Appearance
	views  int
}

func TestCanvasPrefersColorSchemeChangeRepaintsAndKeepsFrameTheme(t *testing.T) {
	dom := js.Global().Get("__flatteTest")
	if dom.IsNull() || dom.IsUndefined() || dom.Get("setColorScheme").Type() != js.TypeFunction {
		t.Fatal("browser DOM shim does not support color-scheme changes")
	}
	dom.Call("setColorScheme", false)

	firstAccent := ds.Pair{Light: ds.Hex("#9a3ee5"), Dark: ds.Hex("#e5a03e")}
	secondAccent := ds.Pair{Light: ds.Hex("#247a48"), Dark: ds.Hex("#ef7597")}
	state := &browserAppearanceState{
		design: ds.Default().With(ds.Seeds{Accent: &firstAccent}),
		other:  ds.Default().With(ds.Seeds{Accent: &secondAccent}),
	}
	app := flatte.App[browserAppearanceState]{
		State: state,
		Handle: func(s *browserAppearanceState, ev flatte.Event, _ flatte.Effects[browserAppearanceState]) {
			s.mu.Lock()
			defer s.mu.Unlock()
			switch ev := ev.(type) {
			case flatte.AppearanceEvent:
				s.events = append(s.events, ev.Appearance)
			case flatte.KeyEvent:
				if ev.Key == flatte.KeyCharacter && ev.Rune == 't' {
					s.design = s.other
				}
			}
		},
		View: func(s *browserAppearanceState, ctx flatte.RenderContext) flatte.Frame {
			s.mu.Lock()
			s.seen = append(s.seen, ctx.Appearance)
			s.views++
			design := s.design
			s.mu.Unlock()
			return flatte.Frame{
				Theme: &design,
				Root: layout.Row{
					NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1), Box: layout.Box{Fill: layout.FillCanvas}},
					Children: []layout.Node{
						layout.Col{NodeBase: layout.NodeBase{ID: "accent", W: layout.Grow(1), H: layout.Grow(1), Box: layout.Box{Fill: layout.FillAccent}}},
						layout.Text{NodeBase: layout.NodeBase{ID: "ansi", W: layout.Fixed(8), H: layout.Fixed(1)}, String: "\x1b[44m        \x1b[0m"},
						layout.Label{NodeBase: layout.NodeBase{ID: "label", W: layout.Grow(1)}, Text: "Canvas appearance"},
					},
				},
			}
		},
	}

	session := flatte.NewSession(context.Background(), app)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runCanvas(ctx, session, Options{}) }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("runCanvas: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Error("canvas host did not stop after cancellation")
		}
		session.Cancel()
		dom.Call("setColorScheme", false)
	}()

	seenAppearance := func(want flatte.Appearance) bool {
		state.mu.Lock()
		defer state.mu.Unlock()
		for _, got := range state.seen {
			if got == want {
				return true
			}
		}
		return false
	}
	fillStyleSeen := func(want string) bool {
		calls := dom.Get("canvasDrawCalls")
		for i := 0; i < calls.Length(); i++ {
			call := calls.Index(i)
			if call.Index(0).String() == "fillRect" && call.Index(1).String() == want {
				return true
			}
		}
		return false
	}
	firstFillStyle := func() string {
		calls := dom.Get("canvasDrawCalls")
		for i := 0; i < calls.Length(); i++ {
			call := calls.Index(i)
			if call.Index(0).String() == "fillRect" {
				return call.Index(1).String()
			}
		}
		return ""
	}
	flushUntil := func(ready func() bool) {
		t.Helper()
		if err := hostconformance.WaitUntil(5*time.Second, func() bool {
			dom.Call("flushAnimationFrame")
			return ready()
		}); err != nil {
			t.Fatal(err)
		}
	}

	light := themeFor(nil, false, &state.design)
	flushUntil(func() bool {
		return seenAppearance(flatte.AppearanceLight) && firstFillStyle() == canvasColor(light.Background)
	})
	state.mu.Lock()
	initialViews := state.views
	state.mu.Unlock()
	dom.Call("clearCanvasCalls")
	dom.Call("setColorScheme", true)
	darkFirst := themeFor(nil, true, &state.design)
	flushUntil(func() bool {
		return seenAppearance(flatte.AppearanceDark) && firstFillStyle() == canvasColor(darkFirst.Background)
	})
	if !fillStyleSeen(canvasColor(darkFirst.Accent)) {
		t.Fatalf("canvas did not paint the selected frame theme's dark accent %s", canvasColor(darkFirst.Accent))
	}
	state.mu.Lock()
	if len(state.events) == 0 || state.events[len(state.events)-1] != flatte.AppearanceDark {
		t.Errorf("appearance events = %v, want a final dark event", state.events)
	}
	if state.views <= initialViews {
		t.Errorf("View calls = %d, want a re-view after the system change", state.views)
	}
	state.mu.Unlock()

	dom.Call("clearCanvasCalls")
	dom.Get("input").Set("value", "t")
	dom.Get("input").Call("__emit", "input", map[string]any{})
	darkSecond := themeFor(nil, true, &state.other)
	flushUntil(func() bool { return fillStyleSeen(canvasColor(darkSecond.Accent)) })
	if fillStyleSeen(canvasColor(darkFirst.Accent)) {
		t.Error("canvas retained the old frame theme's accent after the live theme change")
	}
}

func TestCanvasDoesNotWatchSystemWhenAppearanceIsFixed(t *testing.T) {
	dom := js.Global().Get("__flatteTest")
	before := dom.Call("colorSchemeListenerCount").Int()
	page := &canvasPage{win: js.Global().Get("window"), options: Options{Appearance: flatte.AppearanceLight}}
	page.watchAppearance()
	if !page.mediaQuery.IsUndefined() && !page.mediaQuery.IsNull() {
		t.Fatal("fixed light appearance installed a system color-scheme listener")
	}
	if got := dom.Call("colorSchemeListenerCount").Int(); got != before {
		t.Fatalf("color-scheme listeners = %d, want %d for a fixed appearance", got, before)
	}
}

func TestCanvasHostConformance(t *testing.T) {
	want := hostconformance.Expectations{
		Capabilities: flatte.Capabilities{Alert: true, Notifications: true, Clipboard: true, Drop: true, Mouse: true},
		AlertButton:  0, ExecError: "unsupported", ClipboardRead: true,
		ClipboardValue: hostconformance.ClipboardText, CtrlCDelivered: true,
	}
	if err := hostconformance.Verify(canvasConformanceAdapter{t: t}, want); err != nil {
		t.Fatal(err)
	}
}

type canvasConformanceAdapter struct{ t *testing.T }

func (a canvasConformanceAdapter) Start(app flatte.App[hostconformance.State], state *hostconformance.State, observer *hostconformance.Observer) (hostconformance.Driver, error) {
	a.t.Helper()
	dom := js.Global().Get("__flatteTest")
	if dom.IsNull() || dom.IsUndefined() {
		return nil, fmt.Errorf("browser DOM test shim is not installed")
	}
	dom.Set("hostExit", false)
	dom.Set("inputRemoved", false)
	observer.OnExit = func() { dom.Set("hostExit", true) }
	ctx, cancel := context.WithCancel(context.Background())
	d := &canvasConformanceDriver{dom: dom, state: state, cancel: cancel, done: make(chan error, 1)}
	go func() { d.done <- flatte.Run(ctx, app, Options{}) }()
	return d, nil
}

type canvasConformanceDriver struct {
	dom      js.Value
	state    *hostconformance.State
	cancel   context.CancelFunc
	done     chan error
	finished atomic.Bool
}

func (d *canvasConformanceDriver) Send(ev flatte.KeyEvent) error {
	input := d.dom.Get("input")
	if input.IsNull() || input.IsUndefined() {
		return fmt.Errorf("canvas host has no hidden input")
	}
	name, values := "", map[string]any{}
	switch ev.Key {
	case flatte.KeyCtrlC:
		name, values["ctrlKey"] = "c", true
	case flatte.KeyCharacter:
		input.Set("value", string(ev.Rune))
		input.Call("__emit", "input", map[string]any{})
		return nil
	case flatte.KeyEnter:
		name = "Enter"
	case flatte.KeyTab:
		name = "Tab"
	case flatte.KeyEscape:
		name = "Escape"
	case flatte.KeyBackspace:
		name = "Backspace"
	case flatte.KeyDelete:
		name = "Delete"
	case flatte.KeyUp:
		name = "ArrowUp"
	case flatte.KeyDown:
		name = "ArrowDown"
	case flatte.KeyLeft:
		name = "ArrowLeft"
	case flatte.KeyRight:
		name = "ArrowRight"
	default:
		return fmt.Errorf("canvas adapter cannot encode key %+v", ev)
	}
	if ev.Mod&flatte.ModShift != 0 {
		values["shiftKey"] = true
	}
	if ev.Mod&flatte.ModAlt != 0 {
		values["altKey"] = true
	}
	if ev.Mod&flatte.ModCtrl != 0 {
		values["ctrlKey"] = true
	}
	if ev.Mod&flatte.ModSuper != 0 {
		values["metaKey"] = true
	}
	values["key"] = name
	input.Call("__emit", "keydown", js.ValueOf(values))
	return nil
}

func (d *canvasConformanceDriver) AnswerAlert(int) error { return nil }

func (d *canvasConformanceDriver) Wait(ready func(hostconformance.Snapshot) bool) error {
	return hostconformance.WaitUntil(5*time.Second, func() bool {
		if flush := d.dom.Get("flushAnimationFrame"); flush.Type() == js.TypeFunction {
			flush.Invoke()
		}
		d.pollDone()
		return ready(d.state.Read())
	})
}

func (d *canvasConformanceDriver) Finished() bool { d.pollDone(); return d.finished.Load() }
func (d *canvasConformanceDriver) ClipboardWriteObserved() bool {
	return d.dom.Get("clipboardText").String() == hostconformance.ClipboardText
}

func (d *canvasConformanceDriver) Close() {
	d.cancel()
	_ = hostconformance.WaitUntil(5*time.Second, func() bool { d.pollDone(); return d.finished.Load() })
}

func (d *canvasConformanceDriver) pollDone() {
	select {
	case <-d.done:
		d.finished.Store(true)
	default:
	}
}

// The canvas fits its sizes to its own text: nothing moves at the default
// text, and larger text keeps every row, strip and chip as tall as its line.
func TestCanvasSizesFitTheText(t *testing.T) {
	ctx := js.Global().Get("document").Call("createElement", "canvas").Call("getContext", "2d")
	for _, body := range []float64{13, 15, 18} {
		for _, d := range []ds.Density{ds.Regular, ds.Compact, ds.Comfortable} {
			design := ds.Default().With(ds.Seeds{Density: d})
			design.Type.Body.Size = body
			text := canvasTextLayout{ctx: ctx, theme: fromDesign(&design, false)}
			m := text.metrics()
			line := text.font(layout.TextStyle{}).pitch
			if m.Sizes != design.Size.Fit(line) || m.Sizes.Row < line+2 || m.Sizes.Line != line {
				t.Errorf("%vpt density %v: sizes %+v for a line of %v", body, d, m.Sizes, line)
			}
			if want := design.Size; body == 13 {
				want.Line = line
				if m.Sizes != want {
					t.Errorf("density %v: the default text moved the sizes: %+v, want %+v", d, m.Sizes, want)
				}
			}
			s := layout.LayoutScene(layout.Col{Children: []layout.Node{
				kit.ListRow{ID: "row", Title: "gypsy", Trailing: []layout.Node{kit.Chip{ID: "chip", Text: "12"}.Layout()}}.Layout(),
			}}, 400, 200, m)
			if s.Rects["row"].H != m.Sizes.Row || s.Rects["chip"].H != line {
				t.Errorf("%vpt density %v: row %+v chip %+v", body, d, s.Rects["row"], s.Rects["chip"])
			}
		}
	}
}
