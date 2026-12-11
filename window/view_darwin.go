package window

import (
	"math"
	"strings"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

// windowState is the Go side of one window. AppKit calls the view's methods
// with self, the view, and the delegate's with the window: both find the
// state in states. Main thread only.
type windowState struct {
	ui ui
	m  layout.Metrics
	th theme
	// id is the window's ID ("" the main window); view is its content view.
	id   string
	view objc.ID
	// focused and closeRequested report the window becoming key and the
	// user asking to close it; closeRequested returns whether the app
	// answers (the window stays open), nil or false: it closes.
	focused        func()
	closeRequested func() bool
	// declared is the app's Window for it as last applied (applied: once
	// it has been).
	declared flatte.Window
	applied  bool
	// follow re-resolves th from the system appearance (dark) as it
	// changes; set when Options does not pin a theme or appearance.
	follow, dark bool
	// asked is the appearance the frames fix the window in (unknown: the
	// system's), applied while follow.
	asked flatte.Appearance
	// glass, above 0, is the window's translucency level: its background
	// lies over the blur behind it at glassOpacity. hideTitle has the
	// content under the title bar, its strip dragging the window where
	// nothing is.
	glass     float64
	hideTitle bool
	// design is the app's design system (flatte.WithTheme; nil: the
	// default), followed across appearance switches.
	design *ds.Theme
	// always: Options.Translucent (frames cannot turn it off); effect is
	// the blur view, once made.
	always bool
	effect objc.ID
	titleH float64 // the strip's height in points, with hideTitle
	window objc.ID
	title  string
	// marked is the input method's uncommitted text; caret is where the
	// focused input's caret was last drawn, in view coordinates.
	marked  string
	caret   CGRect
	caretOK bool
	extra   []CGRect // further carets, last drawn (they blink with caret)
	wheel   wheelAccumulator
	across  wheelAccumulator // sideways
	// caretMoved is when the caret last moved; blink redraws at its next
	// blink phase.
	caretMoved time.Time
	blink      *time.Timer
	// frame redraws the next frame of an animated icon or a tooltip due;
	// pace draws frames on the display's refresh (link: its display link,
	// 0 without one).
	frame *time.Timer
	pace  *pacer
	link  objc.ID
	// drawn is the frame the view shows (nil: repaint it all next);
	// prepared, the one a refresh rendered for drawRect: to paint.
	drawn, prepared *drawnFrame
	// cursor is the pointer shape the view shows (see showPointer);
	// inside, that the pointer is over the view.
	cursor pointer
	inside bool
	// cursorWrites counts the times the cursor was written (tests watch
	// that a still pointer writes it once).
	cursorWrites int
	// moved: the pointer has moved over the view since it entered, so the
	// host knows where it rests (followPointer).
	moved bool
}

// The view is the only owner of the window's cursor. AppKit's own cursor
// rects are switched off for the window (makeWindow): they put the arrow
// back whenever they were rebuilt or applied with a stale rect, which fought
// the shape the pointer asked for, so a pointer over buttons strobed between
// shapes. What is left is one writer, applyCursor, which writes the cursor
// only when it is not the one the pointer last asked for (cursor), so a
// redraw, a tick or an unmoved pointer writes nothing. It runs from the
// pointer events, from every drawn frame while the pointer is over the view
// (a layout may move under it), and from cursorUpdate: and mouseEntered:,
// where AppKit says the pointer came back into the view and the cursor is
// written whatever the last one was.

// showPointer shows shape, and keeps it as the view's cursor. Tooltips are
// drawn by the view (withTip): AppKit's view tooltip shows only on entering
// the view, and the whole frame is one view. AppKit may still apply a
// cursor of its own after the event that set one returns (a cursor update
// as the run loop turns), so a shape other than the arrow is checked once
// more when this event is done.
func (st *windowState) showPointer(shape pointer) {
	st.cursor = shape
	st.applyCursor(false)
	if shape != pointerArrow && st.window != 0 {
		post(func() {
			if states[st.view] == st {
				st.reapplyPointer()
			}
		})
	}
}

// applyCursor writes the view's cursor: when it is not the current one, or
// whatever the current one is with force.
func (st *windowState) applyCursor(force bool) {
	want := nsCursor(st.cursor)
	if !force && class("NSCursor").Send(sel("currentCursor")) == want {
		return
	}
	want.Send(sel("set"))
	st.cursorWrites++
}

// reapplyPointer shows the view's cursor again while the pointer is over
// the view, after anything that may have reset it.
func (st *windowState) reapplyPointer() {
	if st.inside {
		st.applyCursor(false)
	}
}

// followPointer shows the shape the frame just drawn gives the pointer
// where it rests: a layout that moved under a still pointer (a splitter
// dragged, a pane shown) changes the cursor without a mouse move. Before
// the host knows where the pointer is, it shows the view's cursor again.
func (st *windowState) followPointer() {
	if !st.inside {
		return
	}
	if st.moved {
		shape, _ := st.ui.refreshPointer()
		st.showPointer(shape)
		return
	}
	st.reapplyPointer()
}

// nsCursor is shape's system cursor.
func nsCursor(shape pointer) objc.ID { return class("NSCursor").Send(sel(cursorName(shape))) }

// cursorName is the NSCursor class method for shape.
func cursorName(shape pointer) string {
	switch shape {
	case pointerHand:
		return "pointingHandCursor"
	case pointerText:
		return "IBeamCursor"
	case pointerResizeColumns:
		return "resizeLeftRightCursor"
	case pointerResizeRows:
		return "resizeUpDownCursor"
	case pointerGrab:
		return "openHandCursor"
	case pointerGrabbing:
		return "closedHandCursor"
	}
	return "arrowCursor"
}

// caretBlink is a caret blink phase, as macOS fields blink.
const caretBlink = 530 * time.Millisecond

// caretOn reports whether a caret that moved since ago shows: on for a
// phase, off for a phase, and so on.
func caretOn(since time.Duration) bool { return since < 0 || (since/caretBlink)%2 == 0 }

// Frame intervals: fades at the display's pace, animated icons at half.
const (
	fadeFrame    = time.Second / 60
	animateFrame = time.Second / 30
)

// frameIn redraws the window after d, for an animation's next frame: at
// the next refresh when d is no longer than one.
func (st *windowState) frameIn(d time.Duration) {
	if d <= fadeFrame && st.link != 0 {
		st.requestFrame()
		return
	}
	redraw := func() {
		post(func() {
			if states[st.view] == st {
				st.requestFrame()
			}
		})
	}
	if st.frame == nil {
		st.frame = time.AfterFunc(d, redraw)
		return
	}
	st.frame.Reset(d)
}

// blinkIn redraws the window after d, for the caret's next blink phase.
func (st *windowState) blinkIn(d time.Duration) {
	redraw := func() {
		post(func() {
			if states[st.view] == st {
				st.requestFrame()
			}
		})
	}
	if st.blink == nil {
		st.blink = time.AfterFunc(d, redraw)
		return
	}
	st.blink.Reset(d)
}

// states are the open windows' states, by view and by window.
var (
	states   = map[objc.ID]*windowState{}
	byWindow = map[objc.ID]*windowState{}
)

func stateOf(view objc.ID) *windowState { return states[view] }

// register makes st findable from its view and window; unregister undoes
// it and stops its blink timer.
func register(st *windowState) {
	states[st.view], byWindow[st.window] = st, st
	st.startPacing()
}

func unregister(st *windowState) {
	delete(states, st.view)
	delete(byWindow, st.window)
	dropAccess(st)
	st.stopPacing()
	if st.effect != 0 {
		st.effect.Send(sel("release"))
		st.effect = 0
	}
	if st.frame != nil {
		st.frame.Stop()
	}
	if st.blink != nil {
		st.blink.Stop()
	}
}

// isDark reports whether view's effective appearance is a dark one.
func isDark(view objc.ID) bool {
	name := plainString(view.Send(sel("effectiveAppearance")).Send(sel("name")))
	return strings.Contains(name, "Dark")
}

// nativeAppearance is the appearance AppKit should apply to the window:
// frame overrides are honored while following the system, and fixed options
// keep their theme's own appearance.
func (st *windowState) nativeAppearance() flatte.Appearance {
	if st.follow {
		return st.asked
	}
	return st.th.appearance
}

// effectiveAppearanceChanged adopts an AppKit appearance before the next
// draw. A fixed option or the last frame's explicit appearance wins over a
// system change.
func (st *windowState) effectiveAppearanceChanged(dark bool) bool {
	if !st.follow || (st.asked != flatte.AppearanceUnknown && st.asked.Dark() != dark) || st.dark == dark {
		return false
	}
	st.dark = dark
	st.th = newTheme(themeFor(nil, dark, st.design))
	st.drawn = nil // every color may change
	st.ui.setAppearance(st.th.appearance)
	return true
}

// setTranslucent puts the window's view over the blur at level, or takes
// it out (0), as the frames ask; a new level repaints the whole view.
func (st *windowState) setTranslucent(level float64) {
	if level == st.glass || states[st.view] != st {
		return // done meanwhile, or the window closed
	}
	was, on := st.glass > 0, level > 0
	st.glass = level
	st.drawn = nil
	switch {
	case on == was:
	case on:
		if st.effect == 0 {
			b := objc.Send[CGRect](st.view, sel("bounds"))
			st.effect = newEffect(b.Size.Width, b.Size.Height)
		}
		putBehind(st.window, st.view, st.effect, st.nativeAppearance())
	default:
		takeOut(st.window, st.view)
	}
	st.view.Send(sel("setNeedsDisplay:"), true)
}

// fixAppearance has the window light or dark, its chrome included, or
// following the system (unknown). Its view then redraws in it.
func (st *windowState) fixAppearance(a flatte.Appearance) {
	if states[st.view] != st {
		return // the window closed
	}
	st.window.Send(sel("setAppearance:"), appearanceObject(a))
	st.view.Send(sel("setNeedsDisplay:"), true)
}

func (st *windowState) setTitle(t string) {
	if t != "" && t != st.title {
		st.title = t
		st.window.Send(sel("setTitle:"), nsString(t))
	}
}

var (
	viewClassOnce sync.Once
	viewClass     objc.Class
	viewClassErr  error
)

// registerViewClass defines FlatteWindowView, the NSView subclass that
// draws scenes and turns AppKit events into Flatte events. It implements
// NSTextInputClient so input methods work.
func registerViewClass() (objc.Class, error) {
	viewClassOnce.Do(func() {
		viewClass, viewClassErr = objc.RegisterClass(
			"FlatteWindowView",
			objc.GetClass("NSView"),
			[]*objc.Protocol{objc.GetProtocol("NSTextInputClient")},
			nil,
			append(viewMethods(), accessViewMethods()...),
		)
	})
	return viewClass, viewClassErr
}

// location is the event's position in the view's (flipped) coordinates.
func location(self, event objc.ID) CGPoint {
	p := objc.Send[CGPoint](event, sel("locationInWindow"))
	return objc.Send[CGPoint](self, sel("convertPoint:fromView:"), p, objc.ID(0))
}

func eventMods(event objc.ID) flatte.Mod {
	return macMods(objc.Send[uint](event, sel("modifierFlags")))
}

// pointerMoved delivers a move without a button (or the pointer entering
// the view) and shows the pointer shape there.
func pointerMoved(self objc.ID, _ objc.SEL, event objc.ID) {
	if st := stateOf(self); st != nil {
		st.inside, st.moved = true, true
		p := location(self, event)
		st.ui.mouse(p.X, p.Y, flatte.MouseNone, flatte.MouseMotion, eventMods(event))
		shape, _ := st.ui.hover(p.X, p.Y)
		st.showPointer(shape)
	}
}

func mouseHandler(button flatte.MouseButton, action flatte.MouseAction) func(objc.ID, objc.SEL, objc.ID) {
	return func(self objc.ID, _ objc.SEL, event objc.ID) {
		if st := stateOf(self); st != nil {
			p := location(self, event)
			// Under a hidden title bar, a press on nothing in the strip is
			// the title bar's: it drags the window, and a double click
			// zooms it.
			if st.hideTitle && button == flatte.MouseLeft && action == flatte.MousePress && p.Y < st.titleH && st.ui.bare(p.X, p.Y) {
				if objc.Send[int](event, sel("clickCount")) == 2 {
					st.window.Send(sel("performZoom:"), objc.ID(0))
				} else {
					st.window.Send(sel("performWindowDragWithEvent:"), event)
				}
				return
			}
			st.ui.mouseClicks(p.X, p.Y, button, action, eventMods(event), objc.Send[int](event, sel("clickCount")))
			// AppKit sends no mouseMoved: while a button is held, so the
			// frame's pointer is applied here.
			if shape, ok := st.ui.pointerAfter(p.X, p.Y, action); ok {
				st.showPointer(shape)
			}
		}
	}
}

// otherMouseHandler is mouseHandler for the buttons past the right one,
// told apart by their number (otherButton); one with no MouseButton is
// dropped.
func otherMouseHandler(action flatte.MouseAction) func(objc.ID, objc.SEL, objc.ID) {
	return func(self objc.ID, cmd objc.SEL, event objc.ID) {
		if button := otherButton(objc.Send[int](event, sel("buttonNumber"))); button != flatte.MouseNone {
			mouseHandler(button, action)(self, cmd, event)
		}
	}
}

// otherButton is AppKit's buttonNumber past the right button as a
// MouseButton: 2 the middle one, 3 and 4 a mouse's back and forward side
// buttons (as browsers number them); MouseNone for any other.
func otherButton(n int) flatte.MouseButton {
	switch n {
	case 2:
		return flatte.MouseMiddle
	case 3:
		return flatte.MouseBack
	case 4:
		return flatte.MouseForward
	}
	return flatte.MouseNone
}

// swipeButton is a trackpad's page swipe (swipeWithEvent:, deltaX ±1) as
// the side button it stands for: a swipe left (+1) goes back and a swipe
// right (-1) forward, as in Safari; MouseNone for a vertical swipe.
func swipeButton(dx float64) flatte.MouseButton {
	switch {
	case dx > 0:
		return flatte.MouseBack
	case dx < 0:
		return flatte.MouseForward
	}
	return flatte.MouseNone
}

// commandKeys maps the editing commands input methods send through
// doCommandBySelector: to keys.
var commandKeys = map[string]flatte.KeyEvent{
	"insertNewline:":         {Key: flatte.KeyEnter},
	"insertTab:":             {Key: flatte.KeyTab},
	"insertBacktab:":         {Key: flatte.KeyTab, Mod: flatte.ModShift},
	"cancelOperation:":       {Key: flatte.KeyEscape},
	"deleteBackward:":        {Key: flatte.KeyBackspace},
	"deleteForward:":         {Key: flatte.KeyDelete},
	"moveUp:":                {Key: flatte.KeyUp},
	"moveDown:":              {Key: flatte.KeyDown},
	"moveLeft:":              {Key: flatte.KeyLeft},
	"moveRight:":             {Key: flatte.KeyRight},
	"moveWordLeft:":          {Key: flatte.KeyLeft, Mod: flatte.ModAlt},
	"moveWordRight:":         {Key: flatte.KeyRight, Mod: flatte.ModAlt},
	"moveToBeginningOfLine:": {Key: flatte.KeyHome},
	"moveToEndOfLine:":       {Key: flatte.KeyEnd},
	"scrollPageUp:":          {Key: flatte.KeyPageUp},
	"scrollPageDown:":        {Key: flatte.KeyPageDown},
}

func viewMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("isFlipped"), Fn: func(objc.ID, objc.SEL) bool { return true }},
		// The display link's refresh (see pacer).
		{Cmd: sel("flatteFrame:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if st := stateOf(self); st != nil && st.pace != nil {
				st.pace.tick()
			}
		}},
		// Drops: files or text, always as a copy.
		{Cmd: sel("draggingEntered:"), Fn: func(objc.ID, objc.SEL, objc.ID) uint { return nsDragOperationCopy }},
		{Cmd: sel("draggingUpdated:"), Fn: func(objc.ID, objc.SEL, objc.ID) uint { return nsDragOperationCopy }},
		{Cmd: sel("performDragOperation:"), Fn: func(self objc.ID, _ objc.SEL, info objc.ID) bool {
			st := stateOf(self)
			if st == nil {
				return false
			}
			paths, text := dropped(info.Send(sel("draggingPasteboard")))
			if len(paths) == 0 && text == "" {
				return false
			}
			p := objc.Send[CGPoint](self, sel("convertPoint:fromView:"), objc.Send[CGPoint](info, sel("draggingLocation")), objc.ID(0))
			st.ui.drop(p.X, p.Y, paths, text)
			return true
		}},
		{Cmd: sel("acceptsFirstResponder"), Fn: func(objc.ID, objc.SEL) bool { return true }},
		{Cmd: sel("viewDidChangeEffectiveAppearance"), Fn: func(self objc.ID, _ objc.SEL) {
			if st := stateOf(self); st != nil {
				st.effectiveAppearanceChanged(isDark(self))
			}
			self.Send(sel("setNeedsDisplay:"), true)
		}},
		{Cmd: sel("acceptsFirstMouse:"), Fn: func(objc.ID, objc.SEL, objc.ID) bool { return true }},
		// The window moves only where the title bar would be (above).
		{Cmd: sel("mouseDownCanMoveWindow"), Fn: func(objc.ID, objc.SEL) bool { return false }},
		{Cmd: sel("drawRect:"), Fn: func(self objc.ID, _ objc.SEL, _ CGRect) {
			if st := stateOf(self); st != nil {
				st.drawView()
			}
		}},
		// Opaque unless translucent: AppKit then draws nothing behind it.
		{Cmd: sel("isOpaque"), Fn: func(self objc.ID, _ objc.SEL) bool {
			st := stateOf(self)
			return st != nil && st.glass == 0
		}},
		{Cmd: sel("keyDown:"), Fn: func(self objc.ID, _ objc.SEL, event objc.ID) {
			st := stateOf(self)
			if st == nil {
				return
			}
			chars := []rune(plainString(event.Send(sel("charactersIgnoringModifiers"))))
			flags := objc.Send[uint](event, sel("modifierFlags"))
			if st.marked == "" && len(chars) == 1 {
				if ev, ok := macKey(chars[0], flags); ok {
					if ev == (flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'v', Mod: flatte.ModSuper}) {
						st.ui.paste() // ⌘V pastes, as in a terminal
						return
					}
					st.ui.key(ev)
					return
				}
			}
			if flags&macCommand != 0 {
				return // the menu's; unclaimed chords are dropped
			}
			// Text, through the input context so input methods see it.
			self.Send(sel("interpretKeyEvents:"), class("NSArray").Send(sel("arrayWithObject:"), event))
		}},
		{Cmd: sel("mouseMoved:"), Fn: pointerMoved},
		{Cmd: sel("mouseEntered:"), Fn: func(self objc.ID, cmd objc.SEL, event objc.ID) {
			pointerMoved(self, cmd, event)
			if st := stateOf(self); st != nil {
				st.applyCursor(true) // back in the view: whatever was there is not ours
			}
		}},
		{Cmd: sel("cursorUpdate:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if st := stateOf(self); st != nil {
				st.inside = true // AppKit asks only while the pointer is over the view
				st.applyCursor(true)
			}
		}},
		{Cmd: sel("mouseExited:"), Fn: func(self objc.ID, _ objc.SEL, event objc.ID) {
			if st := stateOf(self); st != nil {
				st.inside, st.moved = false, false
				st.ui.mouse(-1, -1, flatte.MouseNone, flatte.MouseMotion, eventMods(event))
				shape, _ := st.ui.hover(-1, -1)
				st.showPointer(shape)
			}
		}},
		{Cmd: sel("flagsChanged:"), Fn: func(self objc.ID, _ objc.SEL, event objc.ID) {
			if st := stateOf(self); st != nil {
				st.ui.modifiers(eventMods(event))
				shape, _ := st.ui.refreshPointer()
				st.showPointer(shape)
			}
		}},
		{Cmd: sel("mouseDown:"), Fn: mouseHandler(flatte.MouseLeft, flatte.MousePress)},
		{Cmd: sel("mouseUp:"), Fn: mouseHandler(flatte.MouseLeft, flatte.MouseRelease)},
		{Cmd: sel("mouseDragged:"), Fn: mouseHandler(flatte.MouseLeft, flatte.MouseMotion)},
		{Cmd: sel("rightMouseDown:"), Fn: mouseHandler(flatte.MouseRight, flatte.MousePress)},
		{Cmd: sel("rightMouseUp:"), Fn: mouseHandler(flatte.MouseRight, flatte.MouseRelease)},
		{Cmd: sel("otherMouseDown:"), Fn: otherMouseHandler(flatte.MousePress)},
		{Cmd: sel("otherMouseUp:"), Fn: otherMouseHandler(flatte.MouseRelease)},
		{Cmd: sel("swipeWithEvent:"), Fn: func(self objc.ID, _ objc.SEL, event objc.ID) {
			st := stateOf(self)
			button := swipeButton(objc.Send[float64](event, sel("deltaX")))
			if st == nil || button == flatte.MouseNone {
				return
			}
			p, mod := location(self, event), eventMods(event)
			st.ui.mouseClicks(p.X, p.Y, button, flatte.MousePress, mod, 1)
			st.ui.mouseClicks(p.X, p.Y, button, flatte.MouseRelease, mod, 1)
		}},
		{Cmd: sel("scrollWheel:"), Fn: func(self objc.ID, _ objc.SEL, event objc.ID) {
			st := stateOf(self)
			if st == nil {
				return
			}
			dy := objc.Send[float64](event, sel("scrollingDeltaY"))
			dx := objc.Send[float64](event, sel("scrollingDeltaX"))
			if !objc.Send[bool](event, sel("hasPreciseScrollingDeltas")) {
				dy *= st.m.Line // whole lines from a notched wheel
				dx *= st.m.Column
			}
			p := location(self, event)
			if math.Abs(dx) > math.Abs(dy) { // one way at a time: a swipe is never quite straight
				st.ui.scrollAcross(p.X, p.Y, dx, &st.across, eventMods(event))
				return
			}
			st.ui.scrollPoints(p.X, p.Y, dy, &st.wheel, eventMods(event))
		}},

		// NSTextInputClient. The "document" is the composition alone:
		// committed text goes to the app as key events, so only the marked
		// text has ranges.
		{Cmd: sel("hasMarkedText"), Fn: func(self objc.ID, _ objc.SEL) bool {
			st := stateOf(self)
			return st != nil && st.marked != ""
		}},
		{Cmd: sel("markedRange"), Fn: func(self objc.ID, _ objc.SEL) NSRange {
			st := stateOf(self)
			if st == nil || st.marked == "" {
				return NSRange{Location: nsNotFound}
			}
			return NSRange{Length: uint(utf16Len(st.marked))}
		}},
		{Cmd: sel("selectedRange"), Fn: func(self objc.ID, _ objc.SEL) NSRange {
			st := stateOf(self)
			if st == nil {
				return NSRange{Location: nsNotFound}
			}
			return NSRange{Location: uint(utf16Len(st.marked))}
		}},
		{Cmd: sel("setMarkedText:selectedRange:replacementRange:"), Fn: func(self objc.ID, _ objc.SEL, text objc.ID, _, _ NSRange) {
			if st := stateOf(self); st != nil {
				st.marked = plainString(text)
				st.requestFrame()
			}
		}},
		{Cmd: sel("unmarkText"), Fn: func(self objc.ID, _ objc.SEL) {
			if st := stateOf(self); st != nil && st.marked != "" {
				text := st.marked
				st.marked = ""
				for _, ev := range textKeys(text) {
					st.ui.key(ev)
				}
			}
		}},
		{Cmd: sel("validAttributesForMarkedText"), Fn: func(objc.ID, objc.SEL) objc.ID {
			return class("NSArray").Send(sel("array"))
		}},
		{Cmd: sel("attributedSubstringForProposedRange:actualRange:"), Fn: func(objc.ID, objc.SEL, NSRange, *NSRange) objc.ID {
			return 0
		}},
		{Cmd: sel("insertText:replacementRange:"), Fn: func(self objc.ID, _ objc.SEL, text objc.ID, _ NSRange) {
			if st := stateOf(self); st != nil {
				st.marked = ""
				for _, ev := range textKeys(plainString(text)) {
					st.ui.key(ev)
				}
				st.requestFrame()
			}
		}},
		{Cmd: sel("characterIndexForPoint:"), Fn: func(objc.ID, objc.SEL, CGPoint) uint { return nsNotFound }},
		{Cmd: sel("firstRectForCharacterRange:actualRange:"), Fn: func(self objc.ID, _ objc.SEL, r NSRange, actual *NSRange) CGRect {
			if actual != nil {
				*actual = r
			}
			st := stateOf(self)
			if st == nil || !st.caretOK {
				return CGRect{}
			}
			rect := objc.Send[CGRect](self, sel("convertRect:toView:"), st.caret, objc.ID(0))
			if win := self.Send(sel("window")); win != 0 {
				rect = objc.Send[CGRect](win, sel("convertRectToScreen:"), rect)
			}
			return rect
		}},
		{Cmd: sel("doCommandBySelector:"), Fn: func(self objc.ID, _ objc.SEL, cmd objc.SEL) {
			st := stateOf(self)
			if st == nil {
				return
			}
			for name, ev := range commandKeys {
				if sel(name) == cmd {
					st.ui.key(ev)
					return
				}
			}
		}},
	}
}
