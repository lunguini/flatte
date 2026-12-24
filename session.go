package flatte

import (
	"context"
	"maps"
	"reflect"
	"sync"

	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/internal/sessionaccess"
	"github.com/lunguini/flatte/theme"
)

// Host runs an App through a platform-specific driver selected by Run.
type Host interface {
	Run(context.Context, *Session) error
}

// HostServices installs optional capabilities and services before a Session's
// first step. Apps use Effects for these operations.
type HostServices struct {
	Capabilities  Capabilities
	SetClipboard  func(string)
	ReadClipboard func()
	ShowDialog    func(Dialog, func(DialogResult))
	Notify        func(Notification)
	Beep          func()
	// FocusWindow brings the declared window with the ID to the front with the
	// keyboard; nil where a host has one window.
	FocusWindow func(id string)
	Desktop     func(DesktopCommand)
	// CellSurface enables the shared cell input, layout, dialog, menu, and
	// secondary-window rules. Graphical hosts leave it false.
	CellSurface bool
	// PublishMedia receives the app's current media snapshot after a painted
	// frame. A nil snapshot clears the host's published item.
	PublishMedia func(*NowPlaying)
}

type sessionPolicy struct {
	defaultQuit                    bool
	quitRequests                   bool
	inline                         bool
	dialogResizeRoutesThroughMenus bool
}

// Session is the non-generic, minimal host driver handle for one App[S].
// Application state and generic Effects remain private to this package.
type Session struct {
	mu            sync.Mutex
	pending       []func()
	updates       chan struct{}
	quitting      bool
	started       bool
	exitOnce      sync.Once
	cancel        context.CancelFunc
	start         func(ResizeEvent)
	handle        func(Event)
	trace         func(Event)
	view          func(RenderContext) Frame
	services      func(HostServices)
	step          func(StepInput) StepResult
	actionSink    func(func(action))
	caps          func() Capabilities
	onExit        func()
	menus         func() []Menu
	contextMenu   func(string, MouseEvent) []MenuItem
	windows       func() []Window
	nowPlaying    func() *NowPlaying
	hasNowPlaying bool
	runTerminal   func(context.Context, ...Option) error
	cellSurface   bool
	defaultQuit   bool
	quitRequests  bool
	// preciseScrolling: see WithPreciseScrolling.
	preciseScrolling bool
	inline           bool
	dirty            bool
	publishMedia     func(*NowPlaying)
	cell             *sessionCell
	// theme is the app's design system (WithTheme, UseTheme); nil: the
	// host's default.
	theme        *theme.Theme
	defaultTheme *theme.Theme
	// frameTheme is the last frame's Theme (a copy; nil: none), which wins
	// over theme; themeVersion counts the changes of the theme in effect.
	frameTheme   *theme.Theme
	themeVersion uint64
	cellThemed   bool // the session installed the cell palette (cell surfaces)
}

// UseTheme sets the design system the session's views see in
// RenderContext and its host draws with. Run sets it from WithTheme; an
// offscreen host (a snapshot) calls it before the first step.
func (s *Session) UseTheme(t theme.Theme) { s.theme = &t }

// ThemeVersion counts the changes of the theme in effect (Theme) since the
// session started, as frames set Frame.Theme: a host compares it after a
// view to restyle.
func (s *Session) ThemeVersion() uint64 { return s.themeVersion }

// adoptFrameTheme makes t, a frame's Theme, the theme in effect and
// reports whether that changed it. A cell surface's palette follows.
func (s *Session) adoptFrameTheme(t *theme.Theme) bool {
	switch {
	case t == nil && s.frameTheme == nil:
		return false
	case t == nil:
		s.frameTheme = nil
	case s.frameTheme != nil && reflect.DeepEqual(*t, *s.frameTheme):
		return false
	default:
		c := *t
		s.frameTheme = &c
	}
	s.themeVersion++
	if s.cellSurface {
		if cur := s.Theme(false); cur != nil {
			layout.UseCellTheme(&cur.Dark)
			s.cellThemed = true
		} else if s.cellThemed {
			layout.UseCellTheme(nil)
		}
	}
	return true
}

// Theme is the design system the host draws with: the app's (WithTheme),
// or, for a graphical host, theme.Default(); nil in a terminal without one.
func (s *Session) Theme(graphical bool) *theme.Theme {
	if s.frameTheme != nil {
		return s.frameTheme
	}
	if s.theme != nil {
		return s.theme
	}
	if !graphical {
		return nil
	}
	if s.defaultTheme == nil {
		d := theme.Default()
		s.defaultTheme = &d
	}
	return s.defaultTheme
}

// themed fills ctx's Theme and Palette from the session's theme.
func (s *Session) themed(ctx RenderContext) RenderContext {
	t := s.Theme(ctx.Graphical)
	if t == nil {
		return ctx
	}
	if ctx.Appearance == AppearanceUnknown {
		ctx.Appearance = AppearanceDark
	}
	ctx.Theme, ctx.Palette = t, t.Palette(ctx.Appearance == AppearanceDark)
	return ctx
}

// NewSession wraps an app for an offscreen host. Run constructs sessions
// itself for hosts selected through an Option.
func NewSession[S any](ctx context.Context, app App[S]) *Session { return newSession(ctx, app) }

func newSession[S any](ctx context.Context, app App[S]) *Session {
	if app.State == nil {
		panic("flat: App.State is nil")
	}
	if app.View == nil {
		panic("flat: App.View is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithCancel(ctx)
	if app.Tracer == nil {
		app.Tracer = NoopTracer{}
	}
	s := &Session{updates: make(chan struct{}, 1), cancel: cancel, cell: &sessionCell{}}
	fx := newEffects[S](runCtx, nil, func() {
		s.mu.Lock()
		s.quitting = true
		s.wake()
		s.mu.Unlock()
	})
	s.actionSink = func(enqueue func(action)) { fx.enqueue = enqueue }
	// With App.Panic, app code runs under catch: a panic is reported to the
	// hook on the loop, as an update of its own.
	var catch *catcher
	if app.Panic != nil {
		catch = &catcher{}
		catch.report = func(p Panic) {
			s.enqueue(func() { guardPanicHook(p, func() { app.Panic(app.State, p, fx) }) })
		}
		fx.catch = catch
		app = guardApp(app, catch)
	}
	fx.sendUpdate = func(sendCtx context.Context, update StateUpdate[S]) bool {
		if sendCtx != nil {
			select {
			case <-sendCtx.Done():
				return false
			default:
			}
		}
		s.enqueue(func() { catch.run("update "+update.Name(), func() { ApplyUpdate(app.State, app.Tracer, update) }) })
		return true
	}
	s.start = func(size ResizeEvent) {
		s.mu.Lock()
		if s.started {
			s.mu.Unlock()
			return
		}
		s.started = true
		s.mu.Unlock()
		if app.Init != nil {
			app.Init(app.State, fx)
		}
		if !s.quittingNow() {
			s.handle(size)
		}
	}
	s.handle = func(ev Event) {
		handlerEvent := ev
		if layout, ok := ev.(LayoutEvent); ok {
			handlerEvent = LayoutEvent{
				Rects:       maps.Clone(layout.Rects),
				Frame:       layout.Frame,
				FramePoints: layout.FramePoints,
				PointRects:  maps.Clone(layout.PointRects),
				Line:        layout.Line,
				Faces:       maps.Clone(layout.Faces),
				Window:      layout.Window,

				MeasureProse: layout.MeasureProse,
			}
		}
		s.trace(ev)
		if app.Handle != nil {
			app.Handle(app.State, handlerEvent, fx)
		}
	}
	s.trace = func(ev Event) { app.Tracer.Event(ev) }
	s.view = func(ctx RenderContext) Frame {
		f := app.View(app.State, s.themed(ctx))
		if s.adoptFrameTheme(f.Theme) {
			// Once more, so the frame is viewed in the theme it chose.
			f = app.View(app.State, s.themed(ctx))
		}
		return f
	}
	s.services = func(host HostServices) {
		fx = withHostCapabilities(fx, host.Capabilities)
		fx = withHostClipboard(fx, host.SetClipboard, host.ReadClipboard)
		if host.ShowDialog != nil {
			fx = withHostDialogs(fx, host.ShowDialog)
		}
		if host.Notify != nil {
			fx = withHostNotifications(fx, host.Notify)
		}
		if host.Beep != nil {
			fx.beep = host.Beep
		}
		if host.FocusWindow != nil {
			fx.focusWindow = host.FocusWindow
		}
		if host.Desktop != nil {
			fx = withHostDesktop(fx, host.Desktop)
		}
		s.cellSurface = host.CellSurface
		s.publishMedia = host.PublishMedia
	}
	// A closure, not the method value fx.Capabilities: that would copy fx
	// now, before the host sets its capabilities.
	s.caps = func() Capabilities { return fx.Capabilities() } //nolint:gocritic // see above
	s.onExit = func() {
		if app.OnExit != nil {
			app.OnExit(app.State)
		}
	}
	s.menus = func() []Menu {
		if app.Menus == nil {
			return nil
		}
		return app.Menus(app.State)
	}
	s.contextMenu = func(target string, press MouseEvent) []MenuItem {
		return contextMenuFor(app, target, press)
	}
	s.windows = func() []Window {
		if app.Windows == nil {
			return nil
		}
		return app.Windows(app.State)
	}
	s.hasNowPlaying = app.NowPlaying != nil
	s.nowPlaying = func() *NowPlaying {
		if app.NowPlaying == nil {
			return nil
		}
		return app.NowPlaying(app.State)
	}
	s.step = func(input StepInput) StepResult { return stepSession(s, app, s.cell, input) }
	var reportPanic func(string, any, []byte)
	if catch != nil {
		reportPanic = func(in string, value any, stack []byte) { catch.report(Panic{In: in, Value: value, Stack: stack}) }
	}
	sessionaccess.Register(s, sessionaccess.Access{
		ReportPanic:         reportPanic,
		SetQuitRequests:     func(on bool) { s.quitRequests = on },
		SetPreciseScrolling: func(on bool) { s.preciseScrolling = on },
		SetAsync: func(dispatch func(func()), clock sessionaccess.Clock) {
			fx.dispatch, fx.clock = dispatch, clock
		},
		ConfigureTests: func(config sessionaccess.HarnessEffects) {
			if config.Context != nil {
				fx.ctx = config.Context
			}
			if config.Updates != nil {
				updates, ok := config.Updates.(chan<- StateUpdate[S])
				if !ok {
					panic("flatte: invalid harness update channel")
				}
				fx.updates = updates
			}
			fx.sendUpdate = nil
			if config.SendUpdate != nil {
				fx.updates = nil
				fx.sendUpdate = func(ctx context.Context, update StateUpdate[S]) bool {
					return config.SendUpdate(ctx, update)
				}
			}
			fx.quit, fx.dispatch, fx.clock = config.Quit, config.Dispatch, config.Clock
			if caps, ok := config.Capabilities.(Capabilities); ok {
				fx.caps = caps
			}
			fx.setClipboard, fx.readClipboard = config.SetClipboard, config.ReadClipboard
			fx.dialogs = nil
			if config.ShowDialog != nil {
				fx.dialogs = func(dialog Dialog, done func(DialogResult)) {
					config.ShowDialog(dialog, func(result any) { done(result.(DialogResult)) })
				}
			}
			fx.notify = nil
			if config.Notify != nil {
				fx.notify = func(notification Notification) { config.Notify(notification) }
			}
			fx.beep, fx.focusWindow = config.Beep, config.FocusWindow
			fx.desktop = nil
			if config.Desktop != nil {
				fx.desktop = func(command DesktopCommand) { config.Desktop(command) }
			}
		},
		Close: s.close,
		RunTerminal: func(ctx context.Context, media sessionaccess.Media) error {
			if s.runTerminal == nil {
				return ErrUnsupported
			}
			if media.Commands == nil && media.Publish == nil {
				return s.runTerminal(ctx)
			}
			option := optionFunc(func(config *runConfig) {
				config.mediaCommands = media.Commands.(<-chan MediaEvent)
				config.publishMedia = media.Publish.(func(*NowPlaying))
			})
			return s.runTerminal(ctx, option)
		},
	})
	return s
}

func (s *Session) enqueue(update func()) {
	s.mu.Lock()
	s.pending = append(s.pending, update)
	s.wake()
	s.mu.Unlock()
}

func (s *Session) wake() {
	select {
	case s.updates <- struct{}{}:
	default:
	}
}

// Updates returns a coalesced notification channel. Hosts select on it and
func (s *Session) Updates() <-chan struct{} { return s.updates }

func (s *Session) setActionSink(enqueue func(action)) { s.actionSink(enqueue) }

func (s *Session) quittingNow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.quitting
}

// UseHostServices installs a host's capabilities and optional services. Call
// it before the first StepInput.Start.
func (s *Session) UseHostServices(services HostServices) { s.services(services) }

func (s *Session) useCellPolicy(policy sessionPolicy) {
	s.defaultQuit = policy.defaultQuit
	s.quitRequests = policy.quitRequests
	s.inline = policy.inline
	s.cell.dialogResizeRoutesThroughMenus = policy.dialogResizeRoutesThroughMenus
}

// close calls the app's cleanup hook once and cancels Effects work. Run owns
// this call for selected hosts.
func (s *Session) close() {
	s.exitOnce.Do(func() {
		defer s.cancel()
		defer sessionaccess.Unregister(s)
		if s.onExit != nil {
			s.onExit()
		}
	})
}

// Cancel stops Effects work without calling the app's OnExit hook.
func (s *Session) Cancel() {
	s.cancel()
	sessionaccess.Unregister(s)
}

func runWithHost[S any](ctx context.Context, app App[S], config RunConfig) (bool, error) {
	if config.err != nil {
		return true, config.err
	}
	host := config.selectedHost()
	if host == nil {
		return false, nil
	}
	session := newSession(ctx, app)
	session.quitRequests = config.config.quitRequests
	session.preciseScrolling = config.config.preciseScrolling
	session.theme = config.config.theme
	session.runTerminal = func(runCtx context.Context, options ...Option) error {
		runConfig := applyRunOptions(config.config, options...).config
		terminalApp := app
		terminalApp.OnExit = nil // the outer Run owns the session's OnExit call
		return runTerminalConfig(runCtx, terminalApp, runConfig)
	}
	defer session.close()
	return true, host.Run(ctx, session)
}
