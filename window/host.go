package window

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

// maxLayoutPasses bounds how many LayoutEvents one render delivers, as in
// the terminal cell host.
const maxLayoutPasses = 2

// host drives a Session from window events. It runs on the UI thread only;
// async updates arrive through post. Its embedded surface is the main window.
type host struct {
	*surface
	session *flatte.Session
	state   flatte.HostState
	metrics layout.Metrics
	// access builds every scene's accessibility tree: set once an
	// assistive app asked a window for it (access_darwin.go).
	access  bool
	cancel  context.CancelFunc
	page    bool // a browser page has no process quit or native file panels
	started bool
	// broken are the parts of showing a frame (survive) that panicked and
	// have not run cleanly since.
	broken map[string]bool
	// launchFiles are files the system asked to open before the app
	// started; Init's first step delivers them.
	launchFiles []string

	// stop ends the platform run loop. It is called on the UI thread.
	stop     func()
	quitting bool
	closed   bool

	post func(func())
	// text and clip are the backend's text layout and clipboard (nil: no
	// carets in events; clipboard effects do nothing).
	text textLayout
	clip clipboard
	// menus shows native menus (nil: none); bar is the menu bar it shows.
	menus menuBackend
	bar   []flatte.Menu
	// dialogs shows native dialogs (nil: every dialog answers as
	// cancelled).
	dialogs dialogBackend
	// notes posts notifications (nil: Notify does nothing); active is
	// whether the app is in front, as last reported.
	notes   notifier
	desktop desktopBackend
	media   mediaBackend
	active  bool
	// windows opens and closes the secondary windows (nil: none open);
	// open are the ones open, by ID; focus is the focused window's ID ("" the
	// main window).
	windows windowBackend
	open    map[string]*surface
	// declared is each window the backend shows, as last declared ("" the
	// main window, once the app declares it); manageMain reports the app
	// declared the main window, which it then opens and closes.
	declared   map[string]flatte.Window
	manageMain bool
	// restyle switches the backend to a design system a frame chose
	// (Frame.Theme) and returns its metrics; nil: the backend keeps its
	// style. themeVersion is the session's ThemeVersion it styled for.
	restyle      func(*ds.Theme) layout.Metrics
	themeVersion uint64
	focus        string
}

// surface is one window's share of the host: its view's size, the scene
// drawn in it, and what the backend draws over it on its own.
type surface struct {
	h *host
	// id is the window's ID ("" the main window); invalidate requests a
	// redraw of it, on the UI thread.
	id         string
	invalidate func()

	// appearance is the active theme's, passed to View.
	appearance    flatte.Appearance
	fullScreen    bool    // it fills the screen, passed to View
	width, height float64 // view size in points
	scene         layout.Scene
	title         string
	translucency  float64             // the last frame's TranslucencyLevel
	asked         flatte.Appearance   // the last frame's Appearance
	cursorStyle   *flatte.CursorStyle // the last frame's CursorStyle
	// cursor is a string frame's Frame.Cursor, in cells; Root frames show the
	// focused Input's caret instead.
	cursor       *flatte.Cursor
	pointer      flatte.PointerShape
	mods         flatte.Mod
	pointerX     float64
	pointerY     float64
	pointerKnown bool
	// dragPointer is a frame's Pointer shown during the current button
	// drag (see pointerAfter).
	dragPointer     bool
	delivered       map[string]layout.Rect
	deliveredPoints map[string]layout.PointRect
	deliveredFaces  map[layout.Face]layout.CellSize
	deliveredSize   layout.PointRect // the frame size the last LayoutEvent carried
	deliveredTheme  uint64           // the theme version the last LayoutEvent measured prose in
	// dirty marks the scene stale: the app changed since it was rendered,
	// so carets must be read from a fresh one.
	dirty bool
	// scroll is the wheel turned since the last frame, delivered all at
	// once before the next render or event (see wheel).
	scroll *pendingWheel

	// drag is the ID of the Input a left-button drag began on: pointer
	// events report carets for it until the button is released.
	drag string
	// slide is the slider a left-button drag began on (see sliderMouse).
	slide *sliderDrag
	// goal is the x a run of vertical caret moves keeps, for the Input goalID
	// whose caret the last move left at goalCaret.
	goal      float64
	goalID    string
	goalCaret int
	// pres is what the backend draws on its own and never tells the app:
	// the control under the pointer and the one the left button went down
	// on, and text selected in a Selectable Label. selecting is a drag
	// extending the selection.
	pres presentation
	// over is the IDs under the pointer (all of them, nested ones too);
	// hovers and presses fade their levels; clock is the time (time.Now
	// outside tests).
	over            map[string]bool
	hovers, presses *fader
	clock           func() time.Time
	selecting       bool
	// tip is the tooltip under the pointer and since when it rests there.
	tip tipState
}

// desktopBackend performs native background-utility operations.
type desktopBackend interface{ command(flatte.DesktopCommand) }

// mediaBackend owns one app run's native system media controls.
type mediaBackend interface {
	Update(*flatte.NowPlaying)
	Close()
}

// dialogBackend is a backend's native dialogs.
// notifier posts system notifications, fire and forget.
type notifier interface {
	notify(n flatte.Notification)
	beep()
}

type dialogBackend interface {
	// run shows d modally and returns the user's answer.
	run(d flatte.Dialog) flatte.DialogResult
}

// menuBackend is a backend's native menus.
type menuBackend interface {
	// setBar shows menus in the menu bar.
	setBar(menus []flatte.Menu)
	// popUp shows items as a context menu at (x, y) points in window id
	// until the user chooses or dismisses it, and returns the chosen item's
	// ID ("": none).
	popUp(id string, items []flatte.MenuItem, x, y float64) string
}

// ui is what a window's view needs from the generic host: one window's
// surface.
type ui interface {
	resize(width, height float64)
	setFullScreen(on bool)
	key(flatte.KeyEvent)
	paste()
	modifiers(flatte.Mod)
	hover(x, y float64) (pointer, string)
	refreshPointer() (pointer, string)
	// pointerAfter is the pointer to show after a button event (false:
	// leave it); see surface.pointerAfter.
	pointerAfter(x, y float64, action flatte.MouseAction) (pointer, bool)
	presentation() presentation
	// withTip is a scene with the presentation's tooltip drawn over it.
	withTip(layout.Scene, presentation) layout.Scene
	drop(x, y float64, paths []string, text string)
	mouse(x, y float64, button flatte.MouseButton, action flatte.MouseAction, mod flatte.Mod)
	mouseClicks(x, y float64, button flatte.MouseButton, action flatte.MouseAction, mod flatte.Mod, clicks int)
	// hit is the ID of the node at (x, y) in a fresh scene ("": none).
	hit(x, y float64) string
	// bare reports whether nothing of the app's is at (x, y) but, at most,
	// a node filling the whole frame (a root with an ID): the press is the
	// window's own, as on a title strip (see surface.bare).
	bare(x, y float64) bool
	// press clicks the node id itself, as assistive technology presses
	// an element (false: no such node).
	press(id string) bool
	wheel(x, y float64, button flatte.MouseButton, notches int, mod flatte.Mod)
	// scrollPoints is a scroll of delta points at (x, y), positive toward
	// the start (a wheel turned up): fractional lines for an app run
	// WithPreciseScrolling, else whole notches through acc.
	scrollPoints(x, y, delta float64, acc *wheelAccumulator, mod flatte.Mod)
	// scrollAcross is the same sideways, in columns: positive toward the
	// start of the lines.
	scrollAcross(x, y, delta float64, acc *wheelAccumulator, mod flatte.Mod)
	render() layout.Scene
	// survive draws a frame in f: a panic goes to App.Panic (host.survive).
	survive(in string, f func()) bool
	// setAppearance is the active theme's, reported to View from the next
	// render on.
	setAppearance(flatte.Appearance)
	frameTitle() string
	frameTranslucency() float64
	frameAppearance() flatte.Appearance
	frameCursorStyle() *flatte.CursorStyle
	frameCursor() *flatte.Cursor
}

// windowBackend opens and closes a backend's windows.
type windowBackend interface {
	// openWindow shows w, drawn from s, and returns the function that
	// redraws it. For the main window (ID "") it shows the main window
	// again, configured as w.
	openWindow(w flatte.Window, s ui) (invalidate func())
	// updateWindow applies w's changed declaration to its open window.
	updateWindow(w flatte.Window)
	// closeWindow closes window id; the main window ("") it hides.
	closeWindow(id string)
	// focusWindow brings window id to the front with the keyboard.
	focusWindow(id string)
}

// presentation is what a backend draws on its own.
type presentation struct {
	hovered, pressed string
	sel              textSel
	scroll           textScroll
	// hovers and presses are the nodes under the pointer and under a
	// pressed left button, by ID, as levels fading in and out (0..1);
	// moving reports a fade still under way (the view draws again soon).
	// now is the time they are for, which animated icons also follow.
	hovers, presses map[string]float64
	moving          bool
	now             time.Time
	// tip is the tooltip to draw at (tipX, tipY), the pointer; tipWait,
	// when positive, is how long until a resting pointer's tooltip shows
	// (the view draws again then).
	tip        string
	tipX, tipY float64
	tipWait    time.Duration
	tipWhole   layout.TextOp // the cut-off text the tooltip shows whole, over it
}

// textSel is the bytes from..to (either order) selected in the text of the
// Selectable TextOp at index op of the scene — while that op still has the
// same text.
type textSel struct {
	op       int
	text     string
	from, to int
	ok       bool // a selection exists
}

// in is the selection's bytes in the op at index i, from < to; empty
// (0, 0) when the selection is not in it.
func (s textSel) in(i int, op layout.TextOp) (int, int) {
	if !s.ok || i != s.op || op.Text != s.text {
		return 0, 0
	}
	return min(s.from, s.to), max(s.from, s.to)
}

// pointer is the pointer shape a backend shows.
type pointer int

const (
	pointerArrow         pointer = iota
	pointerHand                  // over a control
	pointerText                  // over a text field
	pointerResizeColumns         // over a vertical splitter (Box.Resize)
	pointerResizeRows            // over a horizontal splitter
	pointerGrab                  // Frame.Pointer: an open hand
	pointerGrabbing              // Frame.Pointer: a closed hand
)

// textLayout is where a backend puts carets in the text fields it draws.
type textLayout interface {
	// caretAt is the byte offset into op.Value nearest (x, y) points,
	// clamped into the field.
	caretAt(op layout.InputOp, x, y float64) int
	// caretX is the x of caret within its visual row, from the row's start.
	caretX(op layout.InputOp, caret int) float64
	// caretStep is the caret one visual row up (dir < 0) or down from
	// caret, nearest x within that row; caret itself on the first or last
	// row.
	caretStep(op layout.InputOp, caret, dir int, x float64) int
	// textOffset is the byte offset into op.Text nearest (x, y) points,
	// clamped into the text.
	textOffset(op layout.TextOp, x, y float64) int
}

// clipboard is the system clipboard.
type clipboard interface {
	get() string
	set(text string)
}

type asyncClipboard interface {
	getAsync(func(string))
}

// newHost wires app to a backend. post runs a function on the UI thread
// (from any goroutine); async updates reach the app through it; invalidate
// redraws the main window.
func newSessionHost(ctx context.Context, session *flatte.Session, m layout.Metrics, post func(func()), stop, invalidate func()) *host {
	ctx, cancel := context.WithCancel(ctx)
	h := &host{session: session, metrics: m, cancel: cancel, stop: stop, post: post, open: map[string]*surface{}, declared: map[string]flatte.Window{}}
	h.surface = &surface{h: h, invalidate: invalidate}
	go func() {
		for {
			select {
			case <-session.Updates():
				post(func() {
					if h.closed {
						return
					}
					step := session.Step(flatte.StepInput{UpdatesPending: true})
					h.after(step)
				})
			case <-ctx.Done():
				return
			}
		}
	}()
	return h
}

func (h *host) services() flatte.HostServices {
	return flatte.HostServices{
		Capabilities: h.capabilities(),
		SetClipboard: func(text string) {
			if h.clip != nil {
				h.clip.set(text)
			}
		},
		ReadClipboard: func() {
			if h.clip != nil {
				if clip, ok := h.clip.(asyncClipboard); ok {
					clip.getAsync(func(text string) {
						h.post(func() { h.handle(flatte.ClipboardEvent{Text: text}) })
					})
					return
				}
				text := h.clip.get()
				// Answered after the handler returns, like a terminal's reply.
				h.post(func() { h.handle(flatte.ClipboardEvent{Text: text}) })
			}
		},
		// Dialogs run modally after the handler returns, never inside it.
		ShowDialog: func(d flatte.Dialog, done func(flatte.DialogResult)) {
			h.post(func() {
				if h.dialogs == nil {
					done(flatte.DialogResult{Button: -1})
					return
				}
				done(h.dialogs.run(d))
			})
		},
		Notify: func(n flatte.Notification) {
			if h.notes != nil {
				h.notes.notify(n)
			}
		},
		// After the handler, when a window it declared is open.
		FocusWindow: func(id string) {
			h.post(func() {
				if _, ok := h.open[id]; h.windows != nil && (id == "" || ok) {
					h.windows.focusWindow(id)
				}
			})
		},
		Beep: func() {
			if h.notes != nil {
				h.notes.beep()
			}
		},
		Desktop: func(c flatte.DesktopCommand) {
			h.post(func() {
				if h.quitting || h.desktop == nil {
					return
				}
				if c.Kind == "hide" {
					h.clearDesktopPresentation()
				}
				h.desktop.command(c)
			})
		},
	}
}

// capabilities is what the window supports with the services attached.
func (h *host) capabilities() flatte.Capabilities {
	if h.page {
		return flatte.Capabilities{
			Alert: true, Notifications: h.notes != nil, Clipboard: h.clip != nil,
			Drop: true, Mouse: true,
		}
	}
	return flatte.Capabilities{
		Alert: true, OpenFile: true, SaveFile: true,
		Notifications: h.notes != nil, Clipboard: h.clip != nil,
		Drop: true, Mouse: true, Quit: true,
	}
}

// start installs services, then runs Init and delivers the first resize.
func (h *host) start(width, height float64) {
	h.width, h.height = width, height
	h.session.UseHostServices(h.services())
	resize := flatte.ResizeEvent{Width: h.cols(width), Height: h.lines(height)}
	var events []flatte.Event
	if h.appearance != flatte.AppearanceUnknown {
		events = append(events, flatte.AppearanceEvent{Appearance: h.appearance})
	}
	if len(h.launchFiles) > 0 {
		events = append(events, flatte.OpenFilesEvent{Paths: h.launchFiles})
		h.launchFiles = nil
	}
	step := h.session.Step(flatte.StepInput{Start: &resize, Events: events})
	h.started = true
	h.after(step)
}

// close closes secondary windows and releases the host's goroutines. Run
// owns the Session.OnExit call after the host loop returns.
func (h *host) close() {
	if h.closed {
		return
	}
	h.closed = true
	if h.media != nil {
		h.media.Close()
		h.media = nil
	}
	for id := range h.open {
		if h.windows != nil {
			h.windows.closeWindow(id)
		}
		delete(h.open, id)
		delete(h.declared, id)
	}
	h.cancel()
}

func (h *host) handle(ev flatte.Event) {
	for _, s := range h.surfaces() {
		s.flushWheel()
	}
	step := h.session.Step(flatte.StepInput{Events: []flatte.Event{ev}})
	if !step.Dirty && !step.Quit {
		return
	}
	h.after(step)
}

// after reacts to a state change: stop on quit, else open and close windows
// as declared and redraw them all.
func (h *host) after(step flatte.StepResult) {
	if step.Quit {
		h.quitting = true
		h.stop()
		return
	}
	h.state = h.session.State()
	h.syncWindows(h.state.Windows)
	h.syncMedia()
	if h.desktop != nil {
		h.syncMenus()
	}
	for _, s := range h.surfaces() {
		s.dirty = true
		if s != h.surface || !h.mainHidden() {
			s.invalidate()
		}
	}
}

// syncMedia publishes app-owned metadata after each loop mutation, even
// while the app is hidden or in the background.
func (h *host) syncMedia() {
	if h.media == nil || !h.session.UsesNowPlaying() {
		return
	}
	h.media.Update(h.state.NowPlaying)
}

// mediaCommand posts native commands back onto the UI loop. Callbacks never
// mutate application state, and queued callbacks are discarded after close.
func (h *host) mediaCommand(command flatte.MediaCommand) {
	h.post(func() {
		if h.closed || h.quitting {
			return
		}
		h.handle(flatte.MediaEvent{Command: command})
	})
}

// surfaces is the main window's surface and the open windows'.
func (h *host) surfaces() []*surface {
	out := []*surface{h.surface}
	for _, id := range slices.Sorted(maps.Keys(h.open)) {
		out = append(out, h.open[id])
	}
	return out
}

// syncWindows opens the windows the app declares that are not open,
// updates the open ones whose declaration changed, and closes the open
// ones it no longer declares. The main window takes part once declared.
func (h *host) syncWindows(declared []flatte.Window) {
	if h.windows == nil {
		return
	}
	keep := map[string]bool{}
	for _, w := range declared {
		if keep[w.ID] {
			continue
		}
		keep[w.ID] = true
		prev, open := h.declared[w.ID]
		h.declared[w.ID] = w
		switch {
		case open && prev != w:
			h.windows.updateWindow(w)
		case open:
		case w.ID == "":
			h.manageMain = true
			h.windows.openWindow(w, h.surface)
		default:
			s := &surface{h: h, id: w.ID, dirty: true, invalidate: func() {}}
			h.open[w.ID] = s
			s.invalidate = h.windows.openWindow(w, s)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(h.declared)) {
		if keep[id] {
			continue
		}
		delete(h.declared, id)
		delete(h.open, id)
		h.windows.closeWindow(id)
		if h.focus == id {
			h.focus = "" // the backend reports the next key window
		}
	}
}

// mainHidden reports the app closed its main window (it declared it, and
// no longer does).
func (h *host) mainHidden() bool {
	_, shown := h.declared[""]
	return h.manageMain && !shown
}

// focused reports that window id ("" the main window) became the key
// window; the app hears of it when that changes the focus.
func (h *host) focused(id string) {
	if id == h.focus {
		return
	}
	if _, ok := h.open[id]; id != "" && !ok {
		return
	}
	h.focus = id
	h.handle(flatte.WindowEvent{Window: id, Kind: flatte.WindowFocused})
}

// activated reports the app coming to the front (or leaving it): the app
// hears a FocusEvent, as a terminal reporting focus would send.
func (h *host) activated(on bool) {
	if on == h.active {
		return
	}
	h.active = on
	h.handle(flatte.FocusEvent{Focused: on})
}

// openFiles reports the system asking the app to open paths (Finder,
// the Dock, `open -a`). Before the app starts they wait for its first
// step, so a launch's files are never lost.
func (h *host) openFiles(paths []string) {
	if len(paths) == 0 {
		return
	}
	if !h.started {
		h.launchFiles = append(h.launchFiles, paths...)
		return
	}
	h.handle(flatte.OpenFilesEvent{Paths: paths})
}

// closeRequested reports the user asking to close window id.
func (h *host) closeRequested(id string) {
	if id == "" && h.desktop != nil {
		h.desktop.command(flatte.DesktopCommand{Kind: "hide"})
		h.handle(flatte.DesktopEvent{ID: "close", Source: "window"})
		h.clearDesktopPresentation()
		return
	}
	if _, ok := h.declared[id]; ok {
		h.handle(flatte.WindowEvent{Window: id, Kind: flatte.WindowCloseRequest})
	}
}

// closeMain answers the main window's close button: true when the app
// does (the window stays until the app closes it) — a desktop panel, a
// main window the app declares, or an app that asks before quitting;
// false when the window closes, ending Run.
func (h *host) closeMain() bool {
	switch {
	case h.desktop != nil || h.manageMain:
		h.closeRequested("")
	case h.session.QuitRequests():
		h.quitRequested()
	default:
		return false
	}
	return true
}

// newTab reports the user pressing the "+" of window id's tab bar.
func (h *host) newTab(id string) {
	if _, ok := h.declared[id]; ok || id == "" {
		h.handle(flatte.WindowEvent{Window: id, Kind: flatte.WindowNewTab})
	}
}

// reopen reports the user asking for the app while it shows no window
// (its Dock icon). It returns whether the app handles it: true when it
// declares its main window; otherwise the backend shows the main window.
func (h *host) reopen() bool {
	h.handle(flatte.WindowEvent{Kind: flatte.WindowReopen})
	return h.manageMain
}

// clearDesktopPresentation releases text retained only for host rendering.
// The app owns its state and clears its draft when handling close/hide.
func (h *host) clearDesktopPresentation() {
	h.scene = layout.Scene{}
	h.pres = presentation{}
	h.cursor = nil
	h.dirty = true
}

// focusedSurface is the focused window's surface.
func (h *host) focusedSurface() *surface {
	if s, ok := h.open[h.focus]; ok {
		return s
	}
	return h.surface
}

func (h *host) cols(points float64) int  { return cellsIn(points, h.metrics.Column) }
func (h *host) lines(points float64) int { return cellsIn(points, h.metrics.Line) }

func cellsIn(points, unit float64) int {
	return layout.PointRect{W: points}.Cells(layout.Metrics{Column: unit}).W
}

// quitRequested is the user asking to quit (⌘Q, the main window's close
// button): the app answers it when it opted in with WithQuitRequests (and
// quits with Effects.Quit, or keeps running); otherwise the host stops.
func (h *host) quitRequested() {
	if !h.session.QuitRequests() {
		h.stop()
		return
	}
	h.handle(flatte.QuitRequest{})
}
