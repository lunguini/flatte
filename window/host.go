package window

import (
	"context"
	"maps"
	"math"
	"reflect"
	"slices"
	"time"

	"github.com/charmbracelet/colorprofile"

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
	width, height float64 // view size in points
	scene         layout.Scene
	title         string
	translucent   bool                // the last frame's Translucent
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
	deliveredTheme  uint64 // the theme version the last LayoutEvent measured prose in
	// dirty marks the scene stale: the app changed since it was rendered,
	// so carets must be read from a fresh one.
	dirty bool
	// scroll is the wheel turned since the last frame, delivered all at
	// once before the next render or event (see wheel).
	scroll *pendingWheel

	// drag is the ID of the Input a left-button drag began on: pointer
	// events report carets for it until the button is released.
	drag string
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
	frameTranslucent() bool
	frameAppearance() flatte.Appearance
	frameCursorStyle() *flatte.CursorStyle
	frameCursor() *flatte.Cursor
}

// windowBackend opens and closes a backend's secondary windows.
type windowBackend interface {
	// openWindow shows w, drawn from s, and returns the function that
	// redraws it.
	openWindow(w flatte.Window, s ui) (invalidate func())
	// closeWindow closes window id.
	closeWindow(id string)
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
	h := &host{session: session, metrics: m, cancel: cancel, stop: stop, post: post, open: map[string]*surface{}}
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
		s.invalidate()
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

// syncWindows opens the windows the app declares that are not open, and
// closes the open ones it no longer declares.
func (h *host) syncWindows(declared []flatte.Window) {
	if h.windows == nil {
		return
	}
	keep := map[string]bool{}
	for _, w := range declared {
		if w.ID == "" || keep[w.ID] {
			continue
		}
		keep[w.ID] = true
		if _, ok := h.open[w.ID]; ok {
			continue
		}
		s := &surface{h: h, id: w.ID, dirty: true, invalidate: func() {}}
		h.open[w.ID] = s
		s.invalidate = h.windows.openWindow(w, s)
	}
	for id := range h.open {
		if !keep[id] {
			delete(h.open, id)
			h.windows.closeWindow(id)
			if h.focus == id {
				h.focus = "" // the backend reports the next key window
			}
		}
	}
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
	if _, ok := h.open[id]; ok {
		h.handle(flatte.WindowEvent{Window: id, Kind: flatte.WindowCloseRequest})
	}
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

// resize records the view size; the main window tells the app its size in
// cells (secondary windows' sizes reach it as LayoutEvents).
func (s *surface) resize(width, height float64) {
	if width == s.width && height == s.height {
		return
	}
	s.width, s.height = width, height
	if s.id == "" {
		s.h.handle(flatte.ResizeEvent{Width: s.h.cols(width), Height: s.h.lines(height)})
		return
	}
	s.dirty = true
	s.invalidate()
}

// key delivers a key event. Up and Down (plain or with Shift) over a
// focused multi-line Input carry the caret one visual row away in the
// backend's layout, keeping the x a run of vertical moves started at.
func (s *surface) key(ev flatte.KeyEvent) {
	h := s.h
	// ⌘C copies selected label text; with none it is the app's.
	if ev == copyKey && s.copySelection() {
		return
	}
	if h.page {
		if menu, ok := menuEventForKey(h.state.Menus, ev); ok {
			h.handle(menu)
			return
		}
	}
	vertical := (ev.Key == flatte.KeyUp || ev.Key == flatte.KeyDown) && ev.Mod&^flatte.ModShift == 0
	if op, ok := s.focusedArea(); vertical && ok && h.text != nil {
		if op.ID != s.goalID || op.Caret != s.goalCaret {
			s.goal = h.text.caretX(op, op.Caret)
		}
		dir := 1
		if ev.Key == flatte.KeyUp {
			dir = -1
		}
		ev.Caret, ev.HasCaret = h.text.caretStep(op, op.Caret, dir, s.goal), true
		s.goalID, s.goalCaret = op.ID, ev.Caret
	}
	h.handle(ev)
}

func menuEventForKey(menus []flatte.Menu, key flatte.KeyEvent) (flatte.MenuEvent, bool) {
	item, ok := flatte.MenuShortcut(menus, key)
	if !ok || item.ID == "" || item.Disabled {
		return flatte.MenuEvent{}, false
	}
	return flatte.MenuEvent{ID: item.ID}, true
}

// control is the control with id in the scene; ok is false when there is
// none or it is disabled.
func (s *surface) control(id string) (layout.ControlOp, bool) { //nolint:unparam // the op, for callers that act on it
	if id == "" {
		return layout.ControlOp{}, false
	}
	for i := len(s.scene.Ops) - 1; i >= 0; i-- {
		if c, ok := s.scene.Ops[i].(layout.ControlOp); ok && c.ID == id {
			return c, !c.Disabled
		}
	}
	return layout.ControlOp{}, false
}

// resizeBox is the axis of the splitter named id (ResizeNone when id is no
// splitter).
func (s *surface) resizeBox(id string) layout.Resize {
	if id == "" {
		return layout.ResizeNone
	}
	for i := len(s.scene.Ops) - 1; i >= 0; i-- {
		if box, ok := s.scene.Ops[i].(layout.BoxOp); ok && box.ID == id {
			return box.Box.Resize
		}
	}
	return layout.ResizeNone
}

// interactiveBox reports a named custom item that requests native hover.
func (s *surface) interactiveBox(id string) bool {
	if id == "" {
		return false
	}
	for i := len(s.scene.Ops) - 1; i >= 0; i-- {
		if box, ok := s.scene.Ops[i].(layout.BoxOp); ok && box.ID == id {
			return box.Box.Interactive
		}
	}
	return false
}

// hover tracks the pointer at (x, y) points (outside the view: x < 0):
// it records the control under it, redrawing when that changes, and
// reports the pointer shape and tooltip to show there.
func (s *surface) hover(x, y float64) (pointer, string) {
	s.pointerX, s.pointerY, s.pointerKnown = x, y, x >= 0 && y >= 0
	scene := s.fresh()
	id, tooltip, shape := "", "", pointerArrow
	inputHovered := false
	if x >= 0 && y >= 0 {
		id, _ = scene.HitTest(x, y)
		tooltip = scene.TooltipAt(x, y)
		if input, ok := s.input(id); ok {
			inputHovered = true
			shape = pointerText
			if inputClearAt(input, x, y) {
				id, shape, tooltip = clearHoverID(id), pointerHand, "Clear text"
			}
		}
	}
	if !inputHovered {
		switch r := s.resizeBox(id); r {
		case layout.ResizeColumns:
			shape, id = pointerResizeColumns, ""
		case layout.ResizeRows:
			shape, id = pointerResizeRows, ""
		default:
			if _, ok := s.control(id); ok || s.interactiveBox(id) || s.runTarget(id) {
				shape = pointerHand
			} else {
				id = ""
			}
		}
	}
	if shape == pointerArrow {
		if _, _, ok := s.selectableAt(x, y); ok {
			shape = pointerText
		}
	}
	if frame, ok := s.framePointer(); ok {
		shape = frame
	}
	tooltip, changed := s.scrollAt(x, y, tooltip)
	changed = changed || id != s.pres.hovered
	s.pres.hovered = id
	if tooltip != s.tip.text {
		changed = changed || s.tip.shown(s.now())
		s.tip = tipState{text: tooltip, x: x, y: y, since: s.now()}
	}
	var left []string
	if over := s.idsAt(x, y); !maps.Equal(over, s.over) {
		left = s.reportsLeaving(over)
		s.over, changed = over, true
		s.faders()
		s.hovers.only(over, s.now())
	}
	if changed {
		s.invalidate()
	}
	for _, id := range left {
		s.h.handle(flatte.LeaveEvent{ID: id, Window: s.id})
	}
	return shape, tooltip
}

// framePointer is the shape the last frame's Pointer asks for; false for
// PointerShapeDefault, which leaves the host's own.
func (s *surface) framePointer() (pointer, bool) {
	switch s.pointer {
	case flatte.PointerShapeHand:
		return pointerHand, true
	case flatte.PointerShapeGrab:
		return pointerGrab, true
	case flatte.PointerShapeGrabbing:
		return pointerGrabbing, true
	}
	return pointerArrow, false
}

// pointerAfter is the pointer shape to show after a button event at (x, y)
// was delivered, and false to leave the shown one. A backend that sends no
// hover while a button is held (AppKit) calls it after each press, drag and
// release. A press or drag shows the frame's Pointer, which an app sets to
// show what it drags, or the arrow once the frame stops asking mid-drag;
// otherwise the shape the drag began with stays. A release hovers at
// (x, y), so the shape follows the frame again at once.
func (s *surface) pointerAfter(x, y float64, action flatte.MouseAction) (pointer, bool) {
	if action == flatte.MouseRelease {
		s.dragPointer = false
		shape, _ := s.hover(x, y)
		return shape, true
	}
	s.fresh()
	shape, ok := s.framePointer()
	switch {
	case ok:
		s.dragPointer = true
		return shape, true
	case s.dragPointer:
		s.dragPointer = false
		return pointerArrow, true
	}
	return pointerArrow, false
}

func (s *surface) refreshPointer() (pointer, string) {
	if !s.pointerKnown {
		return s.hover(-1, -1)
	}
	return s.hover(s.pointerX, s.pointerY)
}

func (s *surface) runTarget(id string) bool {
	if id == "" {
		return false
	}
	for _, op := range s.scene.Ops {
		text, ok := op.(layout.TextOp)
		if !ok {
			continue
		}
		for _, run := range text.Runs {
			if run.ID == id {
				return true
			}
		}
	}
	return false
}

// reportsLeaving is the boxes the pointer was over, and is not now, that
// report it.
func (s *surface) reportsLeaving(over map[string]bool) []string {
	var out []string
	for _, op := range s.scene.Ops {
		if b, ok := op.(layout.BoxOp); ok && b.Box.ReportLeave && b.ID != "" && s.over[b.ID] && !over[b.ID] {
			out = append(out, b.ID)
		}
	}
	return out
}

// idsAt is the visible ID'd nodes under the pointer, above the topmost overlay.
func (s *surface) idsAt(x, y float64) map[string]bool {
	out := map[string]bool{}
	for _, id := range s.scene.IDsAt(x, y) {
		out[id] = true
	}
	return out
}

func (s *surface) faders() {
	if s.hovers == nil {
		s.hovers, s.presses = newFader(hoverFade), newFader(pressFade)
	}
}

func (s *surface) now() time.Time {
	if s.clock != nil {
		return s.clock()
	}
	return time.Now()
}

// syncMenus shows the app's menu bar when it changed.
func (h *host) syncMenus() {
	if h.menus == nil {
		return
	}
	state := h.session.State()
	h.state.Menus = state.Menus
	var bar []flatte.Menu
	if h.state.Menus != nil {
		bar = h.state.Menus
	}
	if !reflect.DeepEqual(bar, h.bar) {
		h.bar = bar
		h.menus.setBar(bar)
	}
}

// copyKey is ⌘C.
var copyKey = flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'c', Mod: flatte.ModSuper}

// copySelection copies the selected label text, reporting whether there
// was any.
func (s *surface) copySelection() bool {
	if s.h.clip == nil {
		return false
	}
	text := s.selectedText()
	if text != "" {
		s.h.clip.set(text)
	}
	return text != ""
}

// menuChosen delivers the menu bar's choice of the item with id — except
// that the app's Copy (an item with the ⌘C shortcut) copies selected label
// text in the focused window when there is some, as Copy acts on the
// selection in native apps.
func (h *host) menuChosen(id string) {
	if it, ok := findMenuItem(h.bar, id); ok && slices.Contains(it.Keys, copyKey) && h.focusedSurface().copySelection() {
		return
	}
	h.handle(flatte.MenuEvent{ID: id})
}

// findMenuItem is the command with id in menus.
func findMenuItem(menus []flatte.Menu, id string) (flatte.MenuItem, bool) {
	var find func(items []flatte.MenuItem) (flatte.MenuItem, bool)
	find = func(items []flatte.MenuItem) (flatte.MenuItem, bool) {
		for _, it := range items {
			if len(it.Items) > 0 {
				if sub, ok := find(it.Items); ok {
					return sub, true
				}
			} else if !it.Separator && it.ID == id {
				return it, true
			}
		}
		return flatte.MenuItem{}, false
	}
	for _, m := range menus {
		if it, ok := find(m.Items); ok {
			return it, true
		}
	}
	return flatte.MenuItem{}, false
}

// drop delivers files or text dropped at (x, y) points as a DropEvent,
// located as mouse events are.
func (s *surface) drop(x, y float64, paths []string, text string) {
	h := s.h
	scene := s.fresh()
	ev := flatte.DropEvent{X: h.cols(x), Y: h.lines(y), Paths: paths, Text: text, Window: s.id}
	if id, r := scene.HitTest(x, y); id != "" {
		ev.Target, ev.TargetRect = id, r.Cells(h.metrics)
		ev.X = ev.TargetRect.X + h.cols(x-r.X)
		ev.Y = ev.TargetRect.Y + h.lines(y-r.Y)
	}
	h.handle(ev)
}

// presentation is what to draw over the scene, with the hover and press
// levels of now.
func (s *surface) presentation() presentation {
	p := s.pres
	s.faders()
	p.now = s.now()
	var moved bool
	p.hovers, p.moving = s.hovers.levels(p.now)
	p.presses, moved = s.presses.levels(p.now)
	p.moving = p.moving || moved
	if t := s.tip; t.text != "" && !t.off {
		if wait := tipDelay - p.now.Sub(t.since); wait > 0 {
			p.tipWait = wait
		} else {
			p.tip, p.tipX, p.tipY = t.text, t.x, t.y
		}
	}
	return p
}

// selectableAt is the topmost Selectable TextOp at (x, y) points, and its
// index in the scene; none under an overlay layer above it, or over an
// Input or a control.
func (s *surface) selectableAt(x, y float64) (int, layout.TextOp, bool) {
	if x < 0 || y < 0 {
		return 0, layout.TextOp{}, false
	}
	id, _ := s.scene.HitTest(x, y)
	if _, ok := s.input(id); ok {
		return 0, layout.TextOp{}, false
	}
	if _, ok := s.control(id); ok {
		return 0, layout.TextOp{}, false
	}
	in := func(r layout.PointRect) bool { return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H }
	for i := len(s.scene.Ops) - 1; i >= 0; i-- {
		switch op := s.scene.Ops[i].(type) {
		case layout.TextOp:
			if op.Selectable && in(op.Rect) && in(op.Clip) {
				return i, op, true
			}
		case layout.LayerOp:
			if in(op.Rect) {
				return 0, layout.TextOp{}, false
			}
		}
	}
	return 0, layout.TextOp{}, false
}

// opAt is the scene's op at index i, if it is an O.
func opAt[O layout.Op](s layout.Scene, i int) (O, bool) {
	var zero O
	if i < 0 || i >= len(s.Ops) {
		return zero, false
	}
	op, ok := s.Ops[i].(O)
	return op, ok
}

// selectedText is the text selected in a label, or "".
func (s *surface) selectedText() string {
	sel := s.pres.sel
	op, ok := opAt[layout.TextOp](s.scene, sel.op)
	if !ok {
		return ""
	}
	a, b := sel.in(sel.op, op)
	return op.Text[a:b]
}

// selectText tracks a left-button press, drag, or release at (x, y) for
// label selection: a press on selectable text starts a selection there (and
// one anywhere else clears it); a drag extends it, clamped to its label.
func (s *surface) selectText(x, y float64, action flatte.MouseAction) {
	text := s.h.text
	before := s.pres.sel
	switch action {
	case flatte.MousePress:
		s.pres.sel, s.selecting = textSel{}, false
		if i, op, ok := s.selectableAt(x, y); ok && text != nil {
			at := text.textOffset(op, x, y)
			s.pres.sel = textSel{op: i, text: op.Text, from: at, to: at, ok: true}
			s.selecting = true
		}
	case flatte.MouseMotion:
		if op, ok := opAt[layout.TextOp](s.scene, s.pres.sel.op); s.selecting && ok && op.Text == s.pres.sel.text {
			s.pres.sel.to = text.textOffset(op, x, y)
		}
	case flatte.MouseRelease:
		s.selecting = false
	}
	if s.pres.sel != before {
		s.invalidate()
	}
}

// paste delivers text as a PasteEvent, as a terminal delivers a paste.
func (s *surface) paste() {
	if s.h.clip != nil {
		s.h.handle(flatte.PasteEvent{Text: s.h.clip.get()})
	}
}

// fresh returns the scene as the app now stands, rendering again when the
// app changed since the last one.
func (s *surface) fresh() layout.Scene {
	s.flushWheel()
	if s.dirty {
		s.render()
	}
	return s.scene
}

// focusedArea is the topmost focused multi-line Input of a fresh scene.
func (s *surface) focusedArea() (layout.InputOp, bool) {
	ops := s.fresh().Ops
	for i := len(ops) - 1; i >= 0; i-- {
		if in, ok := ops[i].(layout.InputOp); ok && in.Focused && in.Multiline {
			return in, true
		}
	}
	return layout.InputOp{}, false
}

// input is the topmost Input with id in the scene.
func (s *surface) input(id string) (layout.InputOp, bool) {
	if id == "" {
		return layout.InputOp{}, false
	}
	for i := len(s.scene.Ops) - 1; i >= 0; i-- {
		if in, ok := s.scene.Ops[i].(layout.InputOp); ok && in.ID == id {
			return in, true
		}
	}
	return layout.InputOp{}, false
}

// inputClearRect is the affordance area inside a nonempty single-line field.
// Its reserved text area is shared by painting and native caret layout.
func inputClearRect(op layout.InputOp) (layout.PointRect, bool) {
	r := op.Rect
	if !op.Clearable || op.Multiline || op.Value == "" || r.W < 24 || r.H < 12 {
		return layout.PointRect{}, false
	}
	return layout.PointRect{X: r.X + r.W - 20, Y: r.Y, W: 20, H: r.H}, true
}
func inputClearAt(op layout.InputOp, x, y float64) bool {
	r, ok := inputClearRect(op)
	return ok && x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H && x >= op.Clip.X && x < op.Clip.X+op.Clip.W && y >= op.Clip.Y && y < op.Clip.Y+op.Clip.H
}
func inputTextRect(op layout.InputOp) layout.PointRect {
	r := op.Rect
	if clear, ok := inputClearRect(op); ok {
		r.W = max(clear.X-r.X-2, 0)
	}
	return r
}
func clearHoverID(id string) string { return id + "\x00clear" }

// mouse delivers a pointer event at (x, y) points (see pointerAt).
//
// Over an ID'd Input the event carries the caret nearest the pointer; a
// left-button drag that began on one keeps targeting it, with carets
// clamped to it, until the button is released.
func (s *surface) mouse(x, y float64, button flatte.MouseButton, action flatte.MouseAction, mod flatte.Mod) {
	s.mouseClicks(x, y, button, action, mod, 1)
}

func (s *surface) modifiers(mod flatte.Mod) {
	if s.mods == mod {
		return
	}
	s.mods = mod
	s.h.handle(flatte.ModifiersEvent{Mod: mod, Window: s.id})
}

func (s *surface) mouseClicks(x, y float64, button flatte.MouseButton, action flatte.MouseAction, mod flatte.Mod, clicks int) {
	h := s.h
	s.mods = mod
	scene := s.fresh()
	id, r := scene.HitTest(x, y)
	dragging := s.drag != "" && button == flatte.MouseLeft && action != flatte.MousePress
	if dragging {
		id, r = s.drag, scene.Rects[s.drag]
	}
	ev := s.pointerAt(x, y, id, r)
	ev.Button, ev.Action, ev.Mod, ev.Clicks = button, action, mod, max(clicks, 1)
	if action == flatte.MousePress && s.tip.text != "" && !s.tip.off {
		// A press hides the tooltip until the pointer moves to another.
		if s.tip.shown(s.now()) {
			s.invalidate()
		}
		s.tip.off = true
	}
	// A right press (or a Control-click, as on macOS) with a context menu
	// shows it instead of being delivered; the choice arrives as a
	// MenuEvent.
	secondary := button == flatte.MouseRight || button == flatte.MouseLeft && mod.Contains(flatte.ModCtrl)
	if secondary && action == flatte.MousePress && h.menus != nil {
		items := h.session.ContextMenuAt(id, ev)
		if len(items) > 0 {
			if chosen := h.menus.popUp(s.id, items, x, y); chosen != "" {
				h.handle(flatte.MenuEvent{ID: chosen, Target: id, Press: ev})
			}
			return
		}
	}
	if op, ok := s.input(id); ok && h.text != nil {
		if !dragging && inputClearAt(op, x, y) && button == flatte.MouseLeft && action == flatte.MousePress {
			ev.Clear = true
			s.drag = ""
		} else {
			ev.Caret, ev.HasCaret = h.text.caretAt(op, x, y), true
			if button == flatte.MouseLeft && action == flatte.MousePress {
				s.drag = id
			}
		}
	}
	if button == flatte.MouseLeft && action == flatte.MouseRelease {
		s.drag = ""
	}
	// A control shows pressed while the left button is down on it.
	if button == flatte.MouseLeft {
		s.selectText(x, y, action)
		pressed := s.pres.pressed
		switch action {
		case flatte.MousePress:
			if _, ok := s.control(id); ok {
				pressed = id
			}
		case flatte.MouseRelease:
			pressed = ""
		}
		if pressed != s.pres.pressed {
			s.pres.pressed = pressed
			s.invalidate()
		}
		// What is under the press shows pressed, fading in and out.
		s.faders()
		switch action {
		case flatte.MousePress:
			s.presses.only(s.idsAt(x, y), s.now())
			s.invalidate()
		case flatte.MouseRelease:
			s.presses.only(nil, s.now())
			s.invalidate()
		}
	}
	h.handle(ev)
}

func (s *surface) hit(x, y float64) string {
	id, _ := s.fresh().HitTest(x, y)
	return id
}

// press delivers a left press and release targeting id at its middle,
// without a hit test: a node inside it there (a list's row, a group's
// option) does not take the press.
func (s *surface) press(id string) bool {
	if id == "" {
		return false
	}
	r, ok := s.fresh().Rects[id]
	if !ok {
		return false
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	for _, action := range []flatte.MouseAction{flatte.MousePress, flatte.MouseRelease} {
		ev := s.pointerAt(x, y, id, r)
		ev.Button, ev.Action, ev.Clicks = flatte.MouseLeft, action, 1
		s.h.handle(ev)
	}
	return true
}

// wheel delivers notches wheel presses at (x, y), all hit-tested against
// one scene: a fast scroll brings many notches at once, and laying the
// frame out again between them made scrolling stutter.
// A trackpad sends scroll events faster than a frame can be rendered, so
// the turns are gathered and delivered once per frame: handling (and
// redrawing) each one on arrival backs the events up, which caps the
// scrolling speed and keeps it going after the gesture ends.
func (s *surface) wheel(x, y float64, button flatte.MouseButton, notches int, mod flatte.Mod) {
	if notches <= 0 {
		return
	}
	s.gatherWheel(x, y, button, mod, false).n += notches
}

func (s *surface) scrollPoints(x, y, delta float64, acc *wheelAccumulator, mod flatte.Mod) {
	line := s.h.metrics.Line
	if line <= 0 || math.IsNaN(delta) || math.IsInf(delta, 0) || delta == 0 {
		return
	}
	s.scrollUnits(x, y, delta, line, flatte.MouseWheelUp, flatte.MouseWheelDown, acc, mod)
}

// scrollAcross is scrollPoints sideways: delta is positive toward the start
// of the lines, and a column is the unit.
func (s *surface) scrollAcross(x, y, delta float64, acc *wheelAccumulator, mod flatte.Mod) {
	col := s.h.metrics.Column
	if col <= 0 || math.IsNaN(delta) || math.IsInf(delta, 0) || delta == 0 {
		return
	}
	s.scrollUnits(x, y, delta, col, flatte.MouseWheelLeft, flatte.MouseWheelRight, acc, mod)
}

func (s *surface) scrollUnits(x, y, delta, line float64, less, more flatte.MouseButton, acc *wheelAccumulator, mod flatte.Mod) {
	if s.h.session.PreciseScrolling() {
		lines := -delta / line
		button := more
		if lines < 0 {
			button = less
		}
		s.gatherWheel(x, y, button, mod, true).lines += lines
		return
	}
	n := acc.notches(delta, line)
	button := less
	if n < 0 {
		button, n = more, -n
	}
	s.wheel(x, y, button, n, mod)
}

// gatherWheel is the scrolling pending for the next frame, for an event at
// (x, y) of button: what was gathered for another button, target or kind
// is delivered first.
func (s *surface) gatherWheel(x, y float64, button flatte.MouseButton, mod flatte.Mod, precise bool) *pendingWheel {
	var scene layout.Scene
	if s.scroll != nil {
		scene = s.scene // targets do not move under a gathered scroll
	} else {
		scene = s.fresh()
	}
	id, r := scene.HitTest(x, y)
	ev := s.pointerAt(x, y, id, r)
	ev.Button, ev.Action, ev.Mod = button, flatte.MousePress, mod
	if op, ok := s.input(id); ok && s.h.text != nil {
		ev.Caret, ev.HasCaret = s.h.text.caretAt(op, x, y), true
	}
	if p := s.scroll; p != nil && (p.ev.Button != ev.Button || p.ev.Mod != ev.Mod || p.ev.Target != ev.Target || p.precise != precise) {
		s.flushWheel()
	}
	if s.scroll == nil {
		s.scroll = &pendingWheel{precise: precise}
	}
	s.scroll.ev = ev
	s.invalidate()
	return s.scroll
}

// pendingWheel is the scrolling gathered for the next frame: n turns of
// ev's button, at its latest position.
type pendingWheel struct {
	ev flatte.MouseEvent
	n  int
	// precise: lines of fractional scrolling, delivered as one event.
	precise bool
	lines   float64
}

// flushWheel delivers the gathered scrolling: one event per turn, as a
// wheel reports them, and one redraw for all of them.
func (s *surface) flushWheel() {
	p := s.scroll
	if p == nil {
		return
	}
	s.scroll = nil
	h := s.h
	var events []flatte.Event
	if p.precise {
		ev := p.ev
		ev.Scroll = p.lines
		events = []flatte.Event{ev}
	} else {
		ev := p.ev
		ev.Scroll = ev.ScrollLines() // ±1, the notch
		events = make([]flatte.Event, p.n)
		for i := range events {
			events[i] = ev
		}
	}
	step := h.session.Step(flatte.StepInput{Events: events})
	h.after(step)
}

// pointerAt is a pointer event at (x, y) points over target id with rect r
// ("": none). The cell coordinates are chosen so that X-TargetRect.X and
// Y-TargetRect.Y are the exact column and line inside the target, even
// though the target is not aligned to the cell grid.
func (s *surface) pointerAt(x, y float64, id string, r layout.PointRect) flatte.MouseEvent {
	h := s.h
	ev := flatte.MouseEvent{X: h.cols(x), Y: h.lines(y), Window: s.id}
	col, line := h.metrics.Column, h.metrics.Line
	if col > 0 && line > 0 {
		ev.PreciseX, ev.PreciseY, ev.HasPrecise = x/col, y/line, true
	}
	if id != "" {
		ev.Target, ev.TargetRect = id, r.Cells(h.metrics)
		ev.X = ev.TargetRect.X + h.cols(x-r.X)
		ev.Y = ev.TargetRect.Y + h.lines(y-r.Y)
		if ev.HasPrecise {
			// In the target's cells, as X and Y are.
			ev.PreciseX = float64(ev.TargetRect.X) + (x-r.X)/col
			ev.PreciseY = float64(ev.TargetRect.Y) + (y-r.Y)/line
		}
	}
	return ev
}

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
		s.translucent = frame.Translucent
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
		if maps.Equal(rects, s.delivered) && maps.Equal(s.scene.Rects, s.deliveredPoints) && maps.Equal(faces, s.deliveredFaces) && s.deliveredTheme == h.themeVersion {
			return s.scene
		}
		s.delivered = rects
		s.deliveredPoints = maps.Clone(s.scene.Rects)
		s.deliveredFaces, s.deliveredTheme = faces, h.themeVersion
		ev := flatte.LayoutEvent{Rects: maps.Clone(rects), PointRects: maps.Clone(s.deliveredPoints), Line: h.metrics.Line, Faces: maps.Clone(faces), Window: s.id, MeasureProse: h.metrics.MeasureProse}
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
		Window: s.id, Graphical: true, Capabilities: s.h.state.Capabilities, Appearance: s.appearance,
	}}).Frame
}

// wheelAccumulator turns precise scroll deltas (trackpads, in points) into
// whole wheel notches of one line each, keeping the remainder.
type wheelAccumulator struct{ rest float64 }

// notches adds delta points (positive scrolls content down, i.e. wheel up)
// and returns how many whole lines to report, signed.
func (w *wheelAccumulator) notches(delta, line float64) int {
	if line <= 0 || math.IsNaN(delta) || math.IsInf(delta, 0) {
		return 0
	}
	w.rest += delta / line
	n := math.Trunc(w.rest)
	w.rest -= n
	return int(n)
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

// frameTranslucent reports the last frame's Translucent.
func (s *surface) frameTranslucent() bool { return s.translucent }

// frameAppearance reports the last frame's Appearance.
func (s *surface) frameAppearance() flatte.Appearance { return s.asked }

// frameCursorStyle reports the last frame's CursorStyle.
func (s *surface) frameCursorStyle() *flatte.CursorStyle { return s.cursorStyle }

// frameCursor is the last rendered string frame's cursor, in cells.
func (s *surface) frameCursor() *flatte.Cursor { return s.cursor }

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
