package window

import (
	"context"
	"errors"
	"image"
	"math"
	"slices"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
	"github.com/lunguini/flatte/window/internal/appkit"
)

var errNotMainThread = errors.New("window: Run must be called from the main goroutine")

const (
	nsActivationPolicyRegular = 0
	nsWindowStyleMask         = 1 | 2 | 4 | 8 // titled, closable, miniaturizable, resizable
	nsFullSizeContentView     = 1 << 15
	nsWindowTitleHidden       = 1
	// NSVisualEffectView: the window's own background material, blending
	// what is behind the window, always active; views sized with their
	// window.
	nsMaterialUnderWindow     = 21
	nsBlendBehindWindow       = 0
	nsEffectActive            = 1
	nsViewSizable             = 2 | 16
	nsBackingStoreBuffered    = 2
	nsTerminateCancel         = 0
	nsEventApplicationDefined = 15
	// NSWindowCollectionBehaviorFullScreenPrimary.
	nsWindowCollectionBehaviorFullScreenPrimary = 1 << 7
)

// newEffect is the blur a translucent window's view draws over: what is
// behind the window, always active. The caller releases it.
func newEffect(width, height float64) objc.ID {
	effect := alloc("NSVisualEffectView").Send(sel("initWithFrame:"), cgRect(0, 0, width, height))
	effect.Send(sel("setMaterial:"), int(nsMaterialUnderWindow))
	effect.Send(sel("setBlendingMode:"), int(nsBlendBehindWindow))
	effect.Send(sel("setState:"), int(nsEffectActive))
	return effect
}

// appearanceObject is the AppKit appearance named by a Flatte light/dark
// value; nil follows the system.
func appearanceObject(a flatte.Appearance) objc.ID {
	var name string
	switch a {
	case flatte.AppearanceLight:
		name = "NSAppearanceNameAqua"
	case flatte.AppearanceDark:
		name = "NSAppearanceNameDarkAqua"
	}
	if name == "" {
		return 0 // nil means inherit the system appearance
	}
	return class("NSAppearance").Send(sel("appearanceNamed:"), nsString(name))
}

// putBehind makes effect the window's content, view drawn over it, and the
// window see-through.
func putBehind(win, view, effect objc.ID, appearance flatte.Appearance) {
	view.Send(sel("retain"))
	view.Send(sel("removeFromSuperview"))
	effect.Send(sel("setFrame:"), objc.Send[CGRect](win.Send(sel("contentView")), sel("frame")))
	win.Send(sel("setContentView:"), effect)
	view.Send(sel("setFrame:"), objc.Send[CGRect](effect, sel("bounds")))
	view.Send(sel("setAutoresizingMask:"), uint(nsViewSizable))
	effect.Send(sel("addSubview:"), view)
	view.Send(sel("release"))
	win.Send(sel("setOpaque:"), false)
	win.Send(sel("setBackgroundColor:"), class("NSColor").Send(sel("clearColor")))
	win.Send(sel("setAppearance:"), appearanceObject(appearance))
	win.Send(sel("makeFirstResponder:"), view)
}

// takeOut makes view the window's content again, opaque.
func takeOut(win, view objc.ID) {
	view.Send(sel("retain"))
	view.Send(sel("removeFromSuperview"))
	win.Send(sel("setContentView:"), view)
	view.Send(sel("release"))
	win.Send(sel("setOpaque:"), true)
	win.Send(sel("setBackgroundColor:"), class("NSColor").Send(sel("windowBackgroundColor")))
	win.Send(sel("makeFirstResponder:"), view)
}

// --- running functions on the main thread ---

var (
	postMu       sync.Mutex
	posted       []func()
	postCallback uintptr
	postOnce     sync.Once
)

// post runs f on the main thread, from any goroutine.
func post(f func()) {
	postOnce.Do(func() {
		postCallback = purego.NewCallback(func(uintptr) { runPosted() })
	})
	postMu.Lock()
	posted = append(posted, f)
	postMu.Unlock()
	dispatchAsyncF(dispatchMainQueue, 0, postCallback)
}

func runPosted() {
	postMu.Lock()
	fs := posted
	posted = nil
	postMu.Unlock()
	for _, f := range fs {
		withPool(f)
	}
}

// Options selects the native window host on macOS.
func (o Options) ConfigureRun(config *flatte.RunConfig) {
	config.UseHost(windowHost{options: o})
}

func Supported() bool { return true }

type windowHost struct{ options Options }

func (h windowHost) Run(ctx context.Context, session *flatte.Session) error {
	return run(ctx, session, h.options)
}

// run enters AppKit on the calling goroutine, which Run documents as main;
// the main thread is locked at init (internal/appkit).
func run(ctx context.Context, session *flatte.Session, opts Options) error {
	if err := loadFrameworks(); err != nil {
		return err
	}
	if pthreadMainNP() == 0 {
		return errNotMainThread
	}
	if err := registerFonts(opts.Fonts); err != nil {
		return err
	}
	var err error
	withPool(func() { err = runWindow(ctx, session, opts) })
	return err
}

// chrome is how a window's frame looks: Options.HideTitleBar (with a strip
// titleH points tall), Translucent, and the appearance its titlebar and blur
// should use (Unknown follows the system).
type chrome struct {
	hideTitle, translucent bool
	titleH                 float64
	appearance             flatte.Appearance
}

func initialWindowAppearance(opts Options, th theme) flatte.Appearance {
	return initialNativeAppearance(opts.follows(), th)
}

func initialNativeAppearance(follows bool, th theme) flatte.Appearance {
	if follows {
		return flatte.AppearanceUnknown
	}
	return th.appearance
}

// makeWindow creates a titled, resizable window of cols×lines cells of m,
// with no smaller than minCols×minLines (at least 20×4), and its view of
// class cls tracking the pointer and accepting drops. When autosave is set
// the window saves its frame under that name and restores it (centered
// otherwise). The caller releases both.
func makeWindow(cls objc.Class, m layout.Metrics, title string, cols, lines, minCols, minLines int, autosave string, ch chrome) (win, view objc.ID) {
	width, height := float64(cols)*m.Column, float64(lines)*m.Line
	view = objc.ID(cls).Send(sel("alloc")).Send(sel("initWithFrame:"), cgRect(0, 0, width, height))
	layerBack(view)
	// Pointer motion without a button, for hover, pointer shapes, and
	// tooltips: entered/exited and moved, while key, over the visible rect;
	// and cursor updates, so the view, not AppKit, picks the cursor there.
	tracking := alloc("NSTrackingArea").Send(sel("initWithRect:options:owner:userInfo:"),
		cgRect(0, 0, 0, 0), uint(nsTrackingMouseEnteredAndExited|nsTrackingMouseMoved|nsTrackingCursorUpdate|nsTrackingActiveInKeyWindow|nsTrackingInVisibleRect), view, objc.ID(0))
	view.Send(sel("addTrackingArea:"), tracking)
	tracking.Send(sel("release"))
	view.Send(sel("registerForDraggedTypes:"), dragTypes())
	mask := uint(nsWindowStyleMask)
	if ch.hideTitle {
		mask |= nsFullSizeContentView
	}
	win = alloc("NSWindow").Send(sel("initWithContentRect:styleMask:backing:defer:"),
		cgRect(0, 0, width, height), mask, uint(nsBackingStoreBuffered), false)
	win.Send(sel("setReleasedWhenClosed:"), false)
	quietWindow(win)
	// The view owns the cursor (see showPointer): AppKit's cursor rects would
	// put their own back.
	win.Send(sel("disableCursorRects"))
	win.Send(sel("setTitle:"), nsString(title))
	// The painter's colors are device RGB: without this they would take the
	// profile of the screen the window is on, and change as it moves.
	win.Send(sel("setColorSpace:"), class("NSColorSpace").Send(sel("sRGBColorSpace")))
	win.Send(sel("setAppearance:"), appearanceObject(ch.appearance))
	if ch.hideTitle {
		win.Send(sel("setTitlebarAppearsTransparent:"), true)
		win.Send(sel("setTitleVisibility:"), int(nsWindowTitleHidden))
		tallTitleBar(win, ch.titleH)
	}
	win.Send(sel("setContentView:"), view)
	if ch.translucent {
		effect := newEffect(width, height)
		putBehind(win, view, effect, ch.appearance)
		effect.Send(sel("release"))
	}
	win.Send(sel("setCollectionBehavior:"), uint(nsWindowCollectionBehaviorFullScreenPrimary))
	win.Send(sel("setContentMinSize:"), CGSize{Width: float64(max(minCols, 20)) * m.Column, Height: float64(max(minLines, 4)) * m.Line})
	win.Send(sel("center"))
	if autosave != "" {
		win.Send(sel("setFrameAutosaveName:"), nsString(autosave))
		win.Send(sel("setFrameUsingName:"), nsString(autosave))
	}
	return win, view
}

// NSViewLayerContentsRedrawPolicy and NSViewLayerContentsPlacement.
const (
	nsLayerRedrawDuringViewResize = 2
	nsLayerPlacementTopLeft       = 11
)

// layerBack gives view a layer: Core Animation composites it, and AppKit
// keeps its pixels between frames, so a frame repaints only the rects it
// invalidates (showFrame). It redraws as the window resizes, its old
// pixels pinned top left until then, never scaled; the layer's scale
// follows the window's screen.
func layerBack(view objc.ID) {
	view.Send(sel("setWantsLayer:"), true)
	view.Send(sel("setLayerContentsRedrawPolicy:"), nsLayerRedrawDuringViewResize)
	view.Send(sel("setLayerContentsPlacement:"), nsLayerPlacementTopLeft)
}

// nativeWindows is the window's windowBackend: secondary windows, each with
// its own view and state, sharing the main window's look, and the main
// window once the app declares it.
type nativeWindows struct {
	cls objc.Class
	// main is the main window's state, whose metrics, theme and design
	// (restyled live) a new window takes.
	main   func() *windowState
	follow bool
	// delegate is every window's delegate; tabs the one of windows in a
	// tab group, which also answers their tab bar's "+".
	delegate, tabs objc.ID
	// focused and closeRequested report window id becoming key and the
	// user asking to close it.
	focused, closeRequested func(id string)
}

func (n nativeWindows) openWindow(w flatte.Window, s ui) func() {
	main := n.main()
	if w.ID == "" {
		n.show(main, w)
		return main.requestFrame
	}
	cols, lines := w.Width, w.Height
	if cols <= 0 {
		cols = 60
	}
	if lines <= 0 {
		lines = 20
	}
	look := chrome{appearance: initialNativeAppearance(n.follow, main.th)}
	if w.HideTitleBar && main.hideTitle {
		look.hideTitle, look.titleH = true, main.titleH
	}
	win, view := makeWindow(n.cls, main.m, w.ID, max(cols, w.MinWidth), max(lines, w.MinHeight), w.MinWidth, w.MinHeight, w.Autosave, look)
	st := &windowState{hideTitle: look.hideTitle, titleH: look.titleH, ui: s, m: main.m, th: main.th, follow: n.follow, dark: isDark(view), window: win, view: view, id: w.ID, title: w.ID, design: main.design}
	id := w.ID
	st.focused = func() { n.focused(id) }
	st.closeRequested = func() bool { n.closeRequested(id); return true }
	register(st)
	if w.Autosave == "" {
		// Cascade from the key window so windows do not stack exactly.
		if key := class("NSApplication").Send(sel("sharedApplication")).Send(sel("keyWindow")); key != 0 {
			f := objc.Send[CGRect](key, sel("frame"))
			win.Send(sel("cascadeTopLeftFromPoint:"), CGPoint{X: f.Origin.X + 24, Y: f.Origin.Y + f.Size.Height - 24})
		}
	}
	n.show(st, w)
	return st.requestFrame
}

// NSWindowOrderingMode.
const nsWindowAbove = 1

// NSWindowTabbingMode.
const (
	nsWindowTabbingModeAutomatic  = 0
	nsWindowTabbingModeDisallowed = 2
)

// show configures st's window as w declares it and brings it to the
// front: as the next tab of w.TabWith's window when that shows and is of
// w's tab group.
func (n nativeWindows) show(st *windowState, w flatte.Window) {
	n.apply(st, w)
	if with := stateByID(w.TabWith); with != nil && with != st && w.TabWith != w.ID && w.TabGroup != "" &&
		with.declared.TabGroup == w.TabGroup && objc.Send[bool](with.window, sel("isVisible")) {
		with.window.Send(sel("addTabbedWindow:ordered:"), st.window, nsWindowAbove)
	}
	orderFront(st.window)
	st.window.Send(sel("makeFirstResponder:"), st.view)
}

func (n nativeWindows) updateWindow(w flatte.Window) {
	if st := stateByID(w.ID); st != nil {
		n.apply(st, w)
	}
}

// apply sets what w declares that can change on an open window: its tab
// group (and with it the delegate that offers a "+"; none: never a tab), its document and
// whether that is edited.
func (n nativeWindows) apply(st *windowState, w flatte.Window) {
	if st.declared == w && st.applied {
		return
	}
	st.declared, st.applied = w, true
	delegate, mode := n.delegate, nsWindowTabbingModeDisallowed
	if w.TabGroup != "" {
		mode = nsWindowTabbingModeAutomatic
		st.window.Send(sel("setTabbingIdentifier:"), nsString(w.TabGroup))
		delegate = n.tabs
	}
	st.window.Send(sel("setTabbingMode:"), mode)
	if delegate != 0 {
		st.window.Send(sel("setDelegate:"), delegate)
	}
	st.window.Send(sel("setRepresentedFilename:"), nsString(w.File))
	st.window.Send(sel("setDocumentEdited:"), w.Edited)
}

func (n nativeWindows) focusWindow(id string) {
	st := stateByID(id)
	if st == nil {
		return
	}
	if objc.Send[bool](st.window, sel("isMiniaturized")) {
		st.window.Send(sel("deminiaturize:"), objc.ID(0))
	}
	orderFront(st.window)
}

func (n nativeWindows) closeWindow(id string) {
	st := stateByID(id)
	if st == nil {
		return
	}
	if id == "" {
		// Hidden, not closed: its view and loop stay for when the app
		// declares it again. A tab leaves its group first, so the others
		// stay.
		if group := st.window.Send(sel("tabGroup")); group != 0 {
			if objc.Send[uint](group.Send(sel("windows")), sel("count")) > 1 {
				group.Send(sel("removeWindow:"), st.window)
			}
		}
		st.window.Send(sel("orderOut:"), objc.ID(0))
		return
	}
	unregister(st)
	st.window.Send(sel("setDelegate:"), objc.ID(0))
	st.window.Send(sel("orderOut:"), objc.ID(0))
	st.window.Send(sel("close"))
	st.view.Send(sel("release"))
	st.window.Send(sel("release"))
}

// usesTabs reports a window that asks for the system's tabs.
func usesTabs(windows []flatte.Window) bool {
	return slices.ContainsFunc(windows, func(w flatte.Window) bool { return w.TabGroup != "" })
}

// stateByID is the open window id's state ("" the main window).
func stateByID(id string) *windowState {
	for _, st := range states {
		if st.id == id {
			return st
		}
	}
	return nil
}

func runWindow(ctx context.Context, session *flatte.Session, opts Options) error {
	if err := appkit.BeginRun(); err != nil {
		return err
	}
	defer appkit.EndRun()
	cols, lines := opts.size()
	nsApp := class("NSApplication").Send(sel("sharedApplication"))
	policy := nsActivationPolicyRegular
	if opts.Desktop != nil {
		policy = 1
	} // accessory: menu-bar utility, no Dock icon
	nsApp.Send(sel("setActivationPolicy:"), activationPolicy(policy))
	cls, err := registerViewClass()
	if err != nil {
		return err
	}
	// Dark and Light share their type, so following the system changes
	// colors only, never the metrics.
	dark := opts.dark(isDark(nsApp))
	design := session.Theme(true)
	th := newTheme(themeFor(opts.Theme, dark, design))
	m := th.metrics()
	title := opts.Title
	if opts.Desktop != nil && opts.Desktop.Title != "" {
		title = opts.Desktop.Title
	}
	if title == "" {
		title = "Flatte"
	}
	win, view := makeWindow(cls, m, title, max(cols, opts.MinWidth), max(lines, opts.MinHeight), opts.MinWidth, opts.MinHeight, opts.Autosave,
		chrome{hideTitle: opts.HideTitleBar, titleH: titleBarPoints(opts), translucent: opts.Translucent, appearance: initialWindowAppearance(opts, th)})
	defer win.Send(sel("release"))
	defer view.Send(sel("release"))
	b := objc.Send[CGRect](view, sel("bounds"))
	width, height := b.Size.Width, b.Size.Height

	stopped := false
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		nsApp.Send(sel("stop:"), objc.ID(0))
		wake(nsApp)
	}
	h := newSessionHost(ctx, session, m, post, stop, func() {
		if st := stateOf(view); st != nil {
			st.requestFrame()
		} else {
			view.Send(sel("setNeedsDisplay:"), true)
		}
	})
	defer h.cancel()
	st := &windowState{ui: h.surface, m: m, th: th, follow: opts.follows(), dark: dark, window: win, view: view, title: title, glass: windowGlass(0, opts.Translucent), always: opts.Translucent, hideTitle: opts.HideTitleBar, titleH: titleBarPoints(opts), design: design}
	if opts.Translucent {
		st.effect = win.Send(sel("contentView")).Send(sel("retain"))
	}
	st.focused = func() { h.focused("") }
	st.closeRequested = h.closeMain
	register(st)
	defer func() {
		for _, other := range states {
			unregister(other)
		}
	}()
	h.text = windowText{th: func() theme { return st.th }}
	h.clip = pasteboard{}
	if session.UsesNowPlaying() {
		media, err := appkit.NewMedia(h.mediaCommand)
		if err != nil {
			return err
		}
		h.media = media
		defer media.Close()
	}

	delegate, err := newDelegate(stop)
	if err != nil {
		return err
	}
	defer delegate.Send(sel("release"))
	nsApp.Send(sel("setDelegate:"), delegate)
	win.Send(sel("setDelegate:"), delegate)
	if _, err := newMenuTarget(); err != nil {
		return err
	}
	menus := nativeMenus{title: title}
	menus.setBar(nil)
	h.menus = menus
	h.dialogs = nativeDialogs{}
	h.notes = osNotifier{}
	h.active = opts.Desktop == nil // regular windows activate below
	delegateActive = h.activated
	defer func() { delegateActive = nil }()
	delegateOpen = h.openFiles
	defer func() { delegateOpen = nil }()
	delegateReopen = h.reopen
	defer func() { delegateReopen = nil }()
	if session.QuitRequests() {
		delegateQuit = h.quitRequested
		defer func() { delegateQuit = nil }()
	}
	h.restyle = func(d *ds.Theme) layout.Metrics {
		for _, o := range states {
			o.design = d
			o.th = newTheme(themeFor(opts.Theme, o.dark, d))
			o.drawn = nil
			o.m = o.th.metrics()
		}
		return st.m
	}
	tabs, doneTabs, err := newTabDelegate(h.newTab)
	if err != nil {
		return err
	}
	defer doneTabs()
	h.windows = nativeWindows{cls: cls, main: func() *windowState { return st }, follow: opts.follows(), delegate: delegate, tabs: tabs,
		focused: h.focused, closeRequested: h.closeRequested}
	barChosen = h.menuChosen
	defer func() { barChosen = nil }()
	var desktop *nativeDesktop
	if opts.Desktop != nil {
		desktop, err = newNativeDesktop(nsApp, win, view, st, h.handle, title)
		if err != nil {
			return err
		}
		defer desktop.close()
		h.desktop = desktop
		h.menus = desktopMenus{nativeMenus: menus, desktop: desktop}
	}

	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			post(stop)
		case <-done:
		}
	}()

	if desktop == nil {
		orderFront(win)
		win.Send(sel("makeFirstResponder:"), view)
	}
	// Launch Services hands a launch's files to the delegate as the app
	// finishes launching: finish before Init, so its first step has them.
	// AppKit adds its window tab commands to the menus then, unless told not
	// to: only an app with tab groups wants them.
	if state := session.State(); len(state.Windows) > 0 {
		class("NSWindow").Send(sel("setAllowsAutomaticWindowTabbing:"), usesTabs(state.Windows))
	}
	nsApp.Send(sel("finishLaunching"))
	h.start(width, height)
	if desktop != nil && !stopped {
		desktop.activate(opts.Desktop.Shortcut)
	}
	if !stopped {
		if desktop == nil {
			activateApp(nsApp)
		}
		nsApp.Send(sel("run"))
	}
	h.close()
	win.Send(sel("setDelegate:"), objc.ID(0))
	nsApp.Send(sel("setDelegate:"), objc.ID(0))
	win.Send(sel("orderOut:"), objc.ID(0))
	return nil
}

// wake posts an empty application event so a stopped run loop returns now
// rather than at the next real event.
func wake(nsApp objc.ID) {
	ev := class("NSEvent").Send(sel("otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:"),
		uint(nsEventApplicationDefined), CGPoint{}, uint(0), 0.0, 0, objc.ID(0), int16(0), 0, 0)
	nsApp.Send(sel("postEvent:atStart:"), ev, true)
}

var (
	delegateClassOnce sync.Once
	delegateClass     objc.Class
	delegateClassErr  error
	delegateStop      func()
	delegateActive    func(bool)
	// delegateQuit, when set, answers ⌘Q instead of stopping (WithQuitRequests).
	delegateQuit func()
	// delegateOpen receives the files the system asks the app to open.
	delegateOpen func([]string)
	// delegateReopen answers the app being reopened with no window
	// visible: true when the app handles it.
	delegateReopen func() bool
)

// newDelegate is the app and window delegate: quitting from the menu or
// closing the window stops the run loop so Run can return (and run OnExit)
// instead of AppKit exiting the process.
func newDelegate(stop func()) (objc.ID, error) {
	delegateStop = stop
	delegateClassOnce.Do(func() {
		delegateClass, delegateClassErr = objc.RegisterClass("FlatteWindowDelegate", objc.GetClass("NSObject"),
			[]*objc.Protocol{objc.GetProtocol("NSApplicationDelegate"), objc.GetProtocol("NSWindowDelegate")}, nil,
			[]objc.MethodDef{
				{Cmd: sel("applicationShouldTerminate:"), Fn: func(objc.ID, objc.SEL, objc.ID) uint {
					if delegateQuit != nil {
						delegateQuit()
						return nsTerminateCancel
					}
					if delegateStop != nil {
						delegateStop()
					}
					return nsTerminateCancel
				}},
				// A secondary window's close button asks the app (it closes
				// when the app stops declaring it); the main window asks
				// when the app answers it (closeMain), else closes, which
				// ends Run.
				{Cmd: sel("windowShouldClose:"), Fn: func(_ objc.ID, _ objc.SEL, win objc.ID) bool {
					if st := byWindow[win]; st != nil && st.closeRequested != nil && st.closeRequested() {
						return false
					}
					return true
				}},
				// A click on the Dock icon with no window showing: the app
				// opens one when it declares its main window; otherwise
				// AppKit shows the main window again.
				{Cmd: sel("applicationShouldHandleReopen:hasVisibleWindows:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID, visible bool) bool {
					if visible || delegateReopen == nil {
						return true
					}
					return !delegateReopen()
				}},
				{Cmd: sel("window:willUseFullScreenPresentationOptions:"), Fn: func(_ objc.ID, _ objc.SEL, win objc.ID, proposed uint) uint {
					if win.Send(sel("toolbar")) == 0 {
						return proposed
					}
					return fullScreenPresentation(proposed)
				}},
				// The window's buttons go as it starts to fill the screen, and
				// are back as it starts to leave.
				{Cmd: sel("windowWillEnterFullScreen:"), Fn: func(_ objc.ID, _ objc.SEL, note objc.ID) {
					fullScreenIs(note.Send(sel("object")), true)
				}},
				{Cmd: sel("windowDidFailToEnterFullScreen:"), Fn: func(_ objc.ID, _ objc.SEL, win objc.ID) { fullScreenIs(win, false) }},
				{Cmd: sel("windowWillExitFullScreen:"), Fn: func(_ objc.ID, _ objc.SEL, note objc.ID) {
					fullScreenIs(note.Send(sel("object")), false)
				}},
				{Cmd: sel("windowDidFailToExitFullScreen:"), Fn: func(_ objc.ID, _ objc.SEL, win objc.ID) { fullScreenIs(win, true) }},
				{Cmd: sel("windowWillClose:"), Fn: func(_ objc.ID, _ objc.SEL, note objc.ID) {
					if st := byWindow[note.Send(sel("object"))]; st != nil && st.id != "" {
						return
					}
					if delegateStop != nil {
						delegateStop()
					}
				}},
				// Finder, the Dock and `open -a` ask the app to open files,
				// at launch and while it runs.
				{Cmd: sel("application:openURLs:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID, urls objc.ID) {
					if delegateOpen != nil {
						delegateOpen(urlPaths(urls))
					}
				}},
				{Cmd: sel("applicationDidBecomeActive:"), Fn: func(objc.ID, objc.SEL, objc.ID) {
					if delegateActive != nil {
						delegateActive(true)
					}
				}},
				{Cmd: sel("applicationDidResignActive:"), Fn: func(objc.ID, objc.SEL, objc.ID) {
					if delegateActive != nil {
						delegateActive(false)
					}
				}},
				{Cmd: sel("windowDidBecomeKey:"), Fn: func(_ objc.ID, _ objc.SEL, note objc.ID) {
					if st := byWindow[note.Send(sel("object"))]; st != nil && st.focused != nil {
						st.focused()
					}
				}},
				// A window not key gets no exit from its tracking area: the
				// pointer may be over another app's window by now.
				{Cmd: sel("windowDidResignKey:"), Fn: func(_ objc.ID, _ objc.SEL, note objc.ID) {
					if st := byWindow[note.Send(sel("object"))]; st != nil {
						st.inside, st.moved = false, false
					}
				}},
			})
	})
	if delegateClassErr != nil {
		return 0, delegateClassErr
	}
	return objc.ID(delegateClass).Send(sel("new")), nil
}

var (
	tabDelegateOnce  sync.Once
	tabDelegateClass objc.Class
	tabDelegateErr   error
	delegateNewTab   func(id string)
)

// newTabDelegate is the delegate of windows in a tab group: the window
// delegate, also answering newWindowForTab:, which shows the "+" in their
// tab bar and reports it pressed for the window whose tab bar it is. done
// releases it and lets go of newTab, so a late "+" reaches no stopped host.
func newTabDelegate(newTab func(id string)) (tabs objc.ID, done func(), err error) {
	delegateNewTab = newTab
	tabDelegateOnce.Do(func() {
		tabDelegateClass, tabDelegateErr = objc.RegisterClass("FlatteTabWindowDelegate", delegateClass, nil, nil,
			[]objc.MethodDef{
				{Cmd: sel("newWindowForTab:"), Fn: func(_ objc.ID, _ objc.SEL, sender objc.ID) {
					st := byWindow[sender]
					if st == nil {
						st = byWindow[class("NSApplication").Send(sel("sharedApplication")).Send(sel("keyWindow"))]
					}
					if st != nil && delegateNewTab != nil {
						delegateNewTab(st.id)
					}
				}},
			})
	})
	if tabDelegateErr != nil {
		delegateNewTab = nil
		return 0, nil, tabDelegateErr
	}
	tabs = objc.ID(tabDelegateClass).Send(sel("new"))
	return tabs, func() {
		tabs.Send(sel("release"))
		delegateNewTab = nil
	}, nil
}

// --- Snapshot ---

const (
	cgImageAlphaPremultipliedLast = 1
	cgBitmapByteOrder32Big        = 4 << 12
)

func snapshot[S any](app flatte.App[S], opts Options, scale float64) (image.Image, error) {
	renderer, err := newSnapshotRenderer(app, opts, scale)
	if err != nil {
		return nil, err
	}
	defer renderer.close()
	return renderer.snapshot()
}

// snapshotRenderer is the offscreen window host used by Snapshot. Keeping its
// session alive also lets tests drive the same appearance entry point a live
// AppKit view uses, then capture the repainted frame without opening a window.
type snapshotRenderer struct {
	host   *host
	state  *windowState
	width  float64
	height float64
	scale  float64
	opts   Options
}

func newSnapshotRenderer[S any](app flatte.App[S], opts Options, scale float64) (*snapshotRenderer, error) {
	if !(scale > 0) || math.IsInf(scale, 0) {
		return nil, errors.New("window: snapshot scale must be positive")
	}
	if err := loadFrameworks(); err != nil {
		return nil, err
	}
	if err := registerFonts(opts.Fonts); err != nil {
		return nil, err
	}
	// The first frame only: async results are dropped, quitting is moot.
	session := flatte.NewSession(context.Background(), app)
	dark := opts.dark(true)
	th := newTheme(themeFor(opts.Theme, dark, session.Theme(true)))
	m := th.metrics()
	cols, lines := opts.size()
	width, height := float64(cols)*m.Column, float64(lines)*m.Line
	h := newSessionHost(context.Background(), session, m, func(func()) {}, func() {}, func() {})
	renderer := &snapshotRenderer{
		host: h, width: width, height: height, scale: scale, opts: opts,
		state: &windowState{ui: h.surface, m: m, th: th, follow: opts.follows(), dark: dark, design: session.Theme(true)},
	}
	h.restyle = func(d *ds.Theme) layout.Metrics { // the frame's Theme
		renderer.state.design = d
		renderer.state.th = newTheme(themeFor(opts.Theme, renderer.state.dark, d))
		renderer.state.m = renderer.state.th.metrics()
		return renderer.state.m
	}
	h.setAppearance(renderer.state.th.appearance)
	h.start(width, height)
	return renderer, nil
}

func (r *snapshotRenderer) close() {
	if r.host != nil {
		r.host.close()
		r.host.session.Cancel()
	}
}

func (r *snapshotRenderer) render() layout.Scene {
	h := r.host
	// render lays out until the cell size stops changing: a real draw
	// remeasures after restyle and sends the app the new cell size before
	// laying out the next frame.
	var scene layout.Scene
	for pass := 0; pass < 3; pass++ {
		version := h.themeVersion
		column, line := h.metrics.Column, h.metrics.Line
		scene = h.render()
		if r.state.follow {
			r.state.asked = h.frameAppearance()
		}
		if h.themeVersion == version || (h.metrics.Column == column && h.metrics.Line == line) {
			break
		}
		h.width = -1
		h.resize(r.width, r.height)
	}
	return scene
}

func (r *snapshotRenderer) snapshot() (image.Image, error) {
	scene := r.render()
	if a := r.host.frameAppearance(); r.state.follow && a != flatte.AppearanceUnknown && a.Dark() != r.state.dark {
		// The frame fixes the other appearance: drawn again in it.
		r.state.effectiveAppearanceChanged(a.Dark())
		scene = r.render()
	}
	th, m := r.state.th, r.state.m
	img := renderScene(scene, th, m, r.width, r.height, r.scale, r.host.frameCursor(), presentation{}, windowGlass(r.host.frameTranslucency(), r.opts.Translucent), r.host.frameCursorStyle())
	return img, nil
}

// renderImage draws scene offscreen into an RGBA image of width×height
// points at scale pixels per point, with pres drawn over it.
func renderImage(scene layout.Scene, th theme, m layout.Metrics, width, height, scale float64, cursor *flatte.Cursor, pres presentation) *image.RGBA {
	return renderScene(scene, th, m, width, height, scale, cursor, pres, 0, nil)
}

// renderScene is renderImage, glass (a translucency level) laying the
// background on transparency as a translucent window lays it on the blur, cellCaret shaping
// the carets of cell grids (Frame.CursorStyle).
func renderScene(scene layout.Scene, th theme, m layout.Metrics, width, height, scale float64, cursor *flatte.Cursor, pres presentation, glass float64, cellCaret *flatte.CursorStyle) *image.RGBA {
	pw, ph := int(math.Ceil(width*scale)), int(math.Ceil(height*scale))
	cs := cgColorSpaceCreateDeviceRGB()
	defer cgColorSpaceRelease(cs)
	ctx := cgBitmapContextCreate(0, uintptr(pw), uintptr(ph), 8, 0, cs, cgImageAlphaPremultipliedLast|cgBitmapByteOrder32Big)
	defer cgContextRelease(ctx)
	// Top-left origin points, as in the flipped view.
	cgContextTranslateCTM(ctx, 0, float64(ph))
	cgContextScaleCTM(ctx, scale, -scale)
	p := &painter{ctx: ctx, m: m, th: th, scale: scale, presentation: pres, glass: glass, cellCaret: cellCaret}
	withPool(func() {
		// Fill the whole bitmap, including the partial pixel the point size
		// rounds up to.
		p.draw(scene, float64(pw)/scale, float64(ph)/scale)
		if cursor != nil {
			p.clip = layout.PointRect{W: width, H: height}
			p.caretAt(float64(cursor.X)*m.Column, float64(cursor.Y)*m.Line, m.Line, th.font(fontKey{mono: true}))
			p.coverCaret()
		}
		p.paintCaret() // a snapshot shows the caret, unblinking
	})
	img := image.NewRGBA(image.Rect(0, 0, pw, ph))
	data, stride := cgBitmapContextGetData(ctx), int(cgBitmapContextGetBytesPer(ctx))
	src := unsafe.Slice((*byte)(data), stride*ph)
	for y := range ph {
		copy(img.Pix[y*img.Stride:y*img.Stride+pw*4], src[y*stride:y*stride+pw*4])
	}
	return img
}

// pasteboard is the system clipboard: NSPasteboard's general pasteboard
// (or, for tests, a private one by name), as plain text.
type pasteboard struct{ name string }

// nsPasteboardTypeString is NSPasteboardTypeString's value.
const nsPasteboardTypeString = "public.utf8-plain-text"

func (b pasteboard) board() objc.ID {
	if b.name == "" && quiet {
		b.name = quietPasteboard // the user's clipboard stays theirs
	}
	if b.name == "" {
		return class("NSPasteboard").Send(sel("generalPasteboard"))
	}
	return class("NSPasteboard").Send(sel("pasteboardWithName:"), nsString(b.name))
}

func (b pasteboard) get() string {
	var text string
	withPool(func() {
		text = plainString(b.board().Send(sel("stringForType:"), nsString(nsPasteboardTypeString)))
	})
	return text
}

func (b pasteboard) set(text string) {
	withPool(func() {
		pb := b.board()
		pb.Send(sel("clearContents"))
		pb.Send(sel("setString:forType:"), nsString(text), nsString(nsPasteboardTypeString))
	})
}

// NSTrackingAreaOptions.
const (
	nsTrackingMouseEnteredAndExited = 0x01
	nsTrackingMouseMoved            = 0x02
	nsTrackingCursorUpdate          = 0x04
	nsTrackingActiveInKeyWindow     = 0x20
	nsTrackingInVisibleRect         = 0x200
)
