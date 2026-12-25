# Flatte Quick Reference

This file is written for both humans and AI coding agents. Start here when you
know what you want to build but not which Flatte API to use.

## Imports

The module path is `github.com/lunguini/flatte` and the package identifier is
`flatte`:

```go
import "github.com/lunguini/flatte"

// Use flatte.Run, flatte.App, flatte.Frame, ...
```

Widget and test helpers are separate packages:

```go
import (
	"github.com/lunguini/flatte/flatest"
	"github.com/lunguini/flatte/flatui"
)
```

## One app, three hosts

Keep application state, `Handle`, and `View` in `app.go`. The same entry point
uses the terminal by default on native builds, the cell grid on a browser page,
or the GUI canvas in a browser / native window when `window.Options` is passed:

```text
myapp/
  app.go
  main.go       # one flatte.Run call
  main_js.go    # optional browser-specific integration
  index.html
  go.mod
```

The `window` directory is a second Go module. A local checkout or workspace
needs both module requirements (and a local `replace` for development):

```go
require (
	github.com/lunguini/flatte v0.5.0
	github.com/lunguini/flatte/window v0.4.0
)
replace github.com/lunguini/flatte => ../flatte
replace github.com/lunguini/flatte/window => ../flatte/window
```

To request a window directly, pass it as an option:

```go
err := flatte.Run(ctx, app, window.Options{Title: "My app"})
```

On macOS this selects a native window; on js/wasm it selects a canvas host and
sets `RenderContext.Graphical`. Without the option, the browser keeps the cell
grid. On other native platforms the option installs no host and `Run` uses the
terminal. `window.Supported()` is true on macOS and js/wasm. `Theme` and `Fonts`
apply to both GUI hosts. On a page, `Title` is the fallback document title;
desktop/window-frame options such as `Desktop`, `Width`, `Height`, `MinWidth`,
`MinHeight`, `Autosave`, `HideTitleBar`, `TitleBarHeight`, and `Translucent` are ignored. A
macOS window with `HideTitleBar` and a taller app-drawn strip sets
`TitleBarHeight` to its height in points: the whole strip drags the window and
the window buttons sit in the middle of the system title bar nearest it (40 or
52 points), which AppKit lays out itself. `Translucent` shows what is behind a
macOS window, blurred, wherever the frame draws no background; a frame's
`Frame.Translucent` does the same frame by frame, so an app can switch it live
(either turns it on; terminals and pages ignore the frame field).
`Frame.Translucency` (0 to 1) sets how much of the blur shows: the window lays
its theme background over the blur at an opacity falling from opaque (0) to the
theme's floor (1), the most see-through tint at which `Text` and
`TextSecondary` keep 4.5:1 and `TextMuted` 3:1 over a black, white or grey
desktop (the system material's own tint is not counted on). The floor is about
0.72 light / 0.75 dark for Flatte's own palettes and higher for schemes whose
secondary text sits near their ground. `Translucent` alone stands for
`DefaultTranslucency` (1); `Frame.TranslucencyLevel()` is the level a frame
asks for.
`Frame.Appearance` (`AppearanceLight`/`AppearanceDark`; unknown follows the
system) fixes a macOS window light or dark frame by frame, its title bar and
menus included, for a live Light/Dark/Match System setting; Options that fix
the appearance or theme win, and other hosts ignore it. A sample
can append `window.Options` when its GUI mode is selected and still call
`flatte.Run` once:

```go
options := []flatte.Option{flatte.WithMouse(flatte.MouseModeCellMotion)}
if gui {
	options = append(options, window.Options{Title: "My app"})
}
err := flatte.Run(ctx, app, options...)
```

`window/media.Controls{}` opts a macOS terminal run into native media controls.
It is a fallback option: passing it with `window.Options` is allowed, and the
window host connects media whenever `App.NowPlaying` is set. On other platforms
`media.Controls{}` has no effect. Conflicting window-host options still return
`flatte.ErrMultipleHosts`. A native window must be started from the main goroutine.

## Writing a host

Host code lives in the root `flatte` package contract. Implement `Host` and
`Option`; `RunConfig` is opaque and `UseHost` selects the driver. Root
`Run` creates the non-generic `*Session` and owns its cleanup and `OnExit`
callback. The driver owns waiting and passes the resulting events, updates,
resize, frame deadline, or quit request to non-blocking `Session.Step`.

`Session` exposes `Step`, `State`, `Updates`, `UseHostServices`,
`Cancel`, `ContextMenu(target)`, `ContextMenuAt(target, press)`, `UsesNowPlaying()`, and
`WindowFrame(id)`. `State` returns copied values for capabilities, menus,
windows, and Now Playing; target-specific queries stay on the session.
`HostServices` installs capabilities and optional clipboard, dialog,
notification, desktop, and media callbacks. Set `CellSurface` for a host that
uses the shared cell menu, dialog, and secondary-window presentation.

The exported contract names are `Host`, `Option`, `RunConfig`,
`ErrMultipleHosts`, `NewSession`, `Session`, `HostServices`,
`HostState`, `StepInput`, and `StepResult`. `Host.Run` takes
`context.Context` and `*Session`; `Option.ConfigureRun` receives
`*RunConfig`; the config provides `UseHost` and `UseFallbackHost`.

The value fields are:

- `HostServices`: `Capabilities`, `SetClipboard`, `ReadClipboard`,
  `ShowDialog`, `Notify`, `Beep`, `Desktop`, `CellSurface`, and
  `PublishMedia`.
- `HostState`: `Capabilities`, `Menus`, `Windows`, and `NowPlaying`.
- `StepInput`: `Events`, `Resize`, `Start`, `UpdatesPending`,
  `FrameDue`, `Quit`, and `RenderContext`.
- `StepResult`: `Frame`, `Paint`, `Dirty`, and `Quit`.

`StepInput` carries events, startup or resize information, whether updates are
pending, whether a frame is due, and the view's `RenderContext`.
`StepResult` reports whether to paint, the prepared cell frame, whether the
state is dirty, and whether the session should stop. A graphical host uses the
step result and its current `RenderContext` to draw its own surface.

Offscreen hosts that create a session outside `Run` can use
`flatte.NewSession`; call `Cancel` when finished. `UseFallbackHost` is
reserved for an optional driver that should run only when no ordinary host was
selected, as with `window/media.Controls{}`. Conflicting ordinary hosts return
`flatte.ErrMultipleHosts`.

An option selects a driver, and the driver calls Step after its own wait:

```go
import (
	"context"

	"github.com/lunguini/flatte"
)

type customHost struct {
	Events <-chan flatte.Event
	Resizes <-chan flatte.ResizeEvent
	Paint  func(flatte.Frame)
}

type customOption struct{ Host customHost }

func (o customOption) ConfigureRun(c *flatte.RunConfig) {
	c.UseHost(o.Host)
}

func (h customHost) Run(ctx context.Context, s *flatte.Session) error {
	s.UseHostServices(flatte.HostServices{CellSurface: true})
	start := flatte.ResizeEvent{Width: 80, Height: 24}
	if s.Step(flatte.StepInput{Start: &start}).Quit {
		return nil
	}
	view := flatte.RenderContext{Width: 80, Height: 24}
	initial := s.Step(flatte.StepInput{FrameDue: true, RenderContext: view})
	if initial.Paint {
		h.Paint(initial.Frame)
	}
	events, resizes := h.Events, h.Resizes
	for {
		select {
		case <-ctx.Done():
			s.Step(flatte.StepInput{Quit: true})
			return nil // Run calls Session cleanup after the driver returns.
		case event, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			r := s.Step(flatte.StepInput{
				Events: []flatte.Event{event}, UpdatesPending: true, FrameDue: true,
				RenderContext: flatte.RenderContext{Width: 80, Height: 24},
			})
			if r.Quit {
				return nil
			}
			if r.Paint {
				h.Paint(r.Frame)
			}
		case size, ok := <-resizes:
			if !ok {
				resizes = nil
				continue
			}
			view.Width, view.Height = size.Width, size.Height
			r := s.Step(flatte.StepInput{
				Resize: &size, UpdatesPending: true, FrameDue: true, RenderContext: view,
			})
			if r.Quit {
				return nil
			}
			if r.Paint {
				h.Paint(r.Frame)
			}
		case <-s.Updates():
			r := s.Step(flatte.StepInput{
				UpdatesPending: true, FrameDue: true,
				RenderContext: flatte.RenderContext{Width: 80, Height: 24},
			})
			if r.Quit {
				return nil
			}
			if r.Paint {
				h.Paint(r.Frame)
			}
		}
	}
}
```

The browser page needs an element with `data-flatte`, a monospace font, a
nonzero CSS size, and `tabindex="0"`. Load the `wasm_exec.js` supplied by the Go
toolchain used to build the module, then instantiate and run the module with
that same toolchain's loader:

```html
<div data-flatte tabindex="0"></div>
<script src="./wasm_exec.js"></script>
<script type="module">
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(
    fetch("./myapp.wasm"), go.importObject);
  go.run(instance);
</script>
```

TinyGo builds use the matching TinyGo runtime loader.

| Support | Terminal | Native window | Browser cell grid | Browser GUI canvas |
|---|---|---|---|---|
| Alert / open / save | Cell dialog | Native panel | Cell alert; open/save fold `ErrNoDialogs` | Browser alert/confirm; open/save fold `ErrNoDialogs` |
| Exec / Suspend / Print | Supported (Print requires inline mode) | Unsupported | Unsupported | Unsupported |
| Notifications | Best effort | Best effort | Best effort, existing permission only | Best effort, existing permission only |
| Clipboard | Terminal OSC 52 | Native clipboard when available | Browser permission/API dependent | Browser permission/API dependent |
| Mouse | Off until `WithMouse` | Always on | Off until `WithMouse` | Always on |
| Drop / graphical point layout | No | Drop and point layout | No | File names/text drops and point layout |
| Images | No | Native scene images | No | Scene images cached through `createImageBitmap`; source fetching still follows browser CORS |
| `App.Menus` / `ContextMenu` | Cell menu | Native menu / popup | Cell menu | Menu shortcuts route; no bar or context popup |
| `App.Windows` | Cell overlay | Native windows, tabs (`TabGroup`), the main window when declared | Cell overlays | Not implemented |
| Default quit | Ctrl+C exits | `fx.Quit()` closes the window | `fx.Quit()` ends `Run`; the page stays, frozen | `fx.Quit()` ends `Run`; the page stays, frozen |
| Run options | `WithInput`, `WithOutput`, `WithInline`, `WithMouse`, `WithReportFocus` honored | `window.Options` selects the window; terminal input/output/mode options do not apply | `WithMouse` honored; `WithInline`, `WithInput`, `WithOutput`, `WithReportFocus` are ignored | `window.Options` selects the canvas; `Theme`/`Fonts` apply; page-irrelevant window options are ignored |

`fx.Capabilities()` in `Handle` and `RenderContext.Capabilities` in `View`
report the same host support, so an app can hide actions the host lacks;
`Graphical` means point-based GUI rendering. Unsupported effects still
answer: `Exec` folds `ErrUnsupported`, dialogs fold `ErrNoDialogs`.
`RenderContext.Appearance` (`AppearanceLight`, `AppearanceDark`, or
`AppearanceUnknown` in terminals) is the window's active theme, by its
background's luminance; the window calls `View` again when the system switches.
Use it only for colors no text or fill role covers (a syntax palette, say), and
`Appearance.Dark()` to treat unknown as dark.
Window hosts also deliver `AppearanceEvent` at startup and when the active
appearance changes, so `Handle` can update state that depends on it. Terminal
hosts do not send appearance changes; unknown uses the dark appearance.
`flatest.StartWith` lets tests set width, height, Graphical, and capabilities,
while `Driver.Resize(w, h)` updates both Handle and View. Use `flatest` for
event and state behavior; native point metrics remain covered by
`window.Snapshot` and window tests.

## Core Shape

Use these names for every app:

| Need | Use |
|---|---|
| App definition | `flatte.App[S]` |
| Run app | `flatte.Run(ctx, app, options...)` |
| App state | One `State` struct owned by the app |
| Input handling | `Handle(s *State, ev flatte.Event, fx flatte.Effects[State])` |
| Rendering | `View(s *State, ctx flatte.RenderContext) flatte.Frame` |
| Quit | `fx.Quit()` |
| Smooth scrolling in a window | `flatte.WithPreciseScrolling()`: a trackpad's wheel events carry fractional lines in `MouseEvent.Scroll` (one gathered event per frame); read `m.ScrollLines()` (±1 per notch elsewhere) and `m.Point()` (fractional cells when `HasPrecise`), and draw the part-way line with `layout.Text.OffsetY` |
| Ask before quitting (unsaved work) | `flatte.WithQuitRequests()`: ⌘Q, the main window's close button, and the default Ctrl+C arrive as `flatte.QuitRequest`; call `fx.Quit()` when ready, or keep running |
| Window size | handle `flatte.ResizeEvent` |
| Window appearance | handle `flatte.AppearanceEvent` |
| Keyboard | type switch to `flatte.KeyEvent` |
| Mouse | `flatte.WithMouse(...)` plus `flatte.MouseEvent` |
| Held modifiers in a window | `flatte.ModifiersEvent`; terminals report them on `MouseEvent` |
| A lone modifier tap (⇧⇧ and the like) in a window | `flatte.ModifiersEvent` with the modifier held, then without, and no `KeyEvent` or `MouseEvent` between; timing and meaning are app code. Terminals do not report it: give such commands a key binding too |
| App pointer cursor | `Frame.Pointer: flatte.PointerShapeHand` for a native hand cursor; `PointerShapeGrab` / `PointerShapeGrabbing` (open / closed hand) for dragging |
| Solved layout of a `Frame.Root` | handle `flatte.LayoutEvent` |
| Inline (non-fullscreen) mode | `flatte.WithInline()` |
| Handle Ctrl+C yourself | `flatte.WithoutDefaultQuit()` |

On native builds, `Run` treats context cancellation, input EOF, and `fx.Quit()`
as clean shutdown and returns `nil` for those paths. It restores terminal state
before returning; `OnExit` runs during cleanup, before that restoration, so
applications that report persistence failures should capture them in `OnExit`
and print them after `Run` returns. A context cancellation is not returned as
`context.Canceled`, is not an update-drain barrier, and `OnExit` observes only
the updates the loop applied before selecting cancellation.

`App.Panic` (opt-in) keeps a panic in app code from ending the process: Init,
Handle, View, Menus, ContextMenu, Windows, NowPlaying, an update as it applies,
and the off-loop work of `Go`/`Latest`/`Stream` and their Scope forms are run
under `recover`, and the hook runs on the loop with a `flatte.Panic` (`In` names
what was running, `Value`, `Stack`; `Where()` is the first stack frame in the
app's own code). The app goes on from its state as the panic left it; a View
that panics shows its last frame and reports once until it draws again; work
that panics folds nothing. A window laying out or drawing a frame (`In`
`"Layout"`, `"Draw"`) is caught too: it keeps its last scene, or skips the
frame, and reports once until a frame lays out or draws again. Without the
hook, panics end the process as before.

```go
app.Panic = func(s *State, p flatte.Panic, fx flatte.Effects[State]) {
	log.Printf("%v\n%s", p, p.Stack)
	s.notice = "Something went wrong (" + p.Where() + ")"
}
```

Input limitations are explicit: F1–F12 key presses are supported, but key
release events and terminal capability/keyboard-enhancement reports are not
currently delivered. IME/composite key text is reduced to its first rune.
`WithInline()` and mouse reporting are mutually exclusive and return
`flatte.ErrInlineMouseUnsupported` from `Run`. Resize events use `SIGWINCH` on
Unix and ultraviolet Windows console events on a real console; cross-compiled
or piped Windows tests do not verify live console resizing.

## Running in a browser

Compile the same `flatte.Run` app for js/wasm, then place a mount element with
`data-flatte` on the page. Standard Go and TinyGo 0.41 use the same call:

```bash
cd cmd
GOOS=js GOARCH=wasm go build -o app.wasm ./flat-landing
tinygo build -target wasm -o app.wasm ./flat-landing
```

Load the `wasm_exec.js` shipped with the matching toolchain. The browser host
renders the cell grid with DOM text nodes by default and reports
`Graphical: false`. Pass `window.Options{}` to select the canvas scene renderer
(`Graphical: true`); it measures text with Canvas, loads supplied fonts with
`FontFace`, scales for device pixel ratio, and displays `layout.Image` sources.
Its browser tests and size checks run through `scripts/wasm-check.sh`. See
[`cmd/flat-landing/web/README.md`](cmd/flat-landing/web/README.md) for the
complete build and serve steps.

## Choose The Right Helper

| If you need... | Use... | Sample |
|---|---|---|
| Text input, one line | `flatui.TextField` | `cmd/flat-form`, `cmd/flat-search` |
| Text input, multiple lines | `flatui.Textarea` | `cmd/flat-editor` |
| A scrollable block of text | `flatui.Viewport` | `cmd/flat-reader` |
| Layout taller than its window (a pane or the whole page) | `layout.Scroll` | `cmd/flat-scroll`, `cmd/flat-landing` |
| A long scrolled page, thousands of rows of any height | `layout.Col{Rows: ...}` in a `layout.Scroll` (see [Long pages](#long-pages)) | |
| Selection in a vertical list | `flatui.List` | `cmd/flat-list` |
| Columnar rows | `flatui.Table` | `cmd/flat-table`, `cmd/flat-workspace` |
| Expand/collapse hierarchy | `flatui.Tree` | `cmd/flat-tree`, `cmd/flat-workspace` |
| Switch focus between panels | `flatui.FocusRing` | `cmd/flat-tree`, `cmd/flat-workspace` |
| Help/footer key metadata | `flatui.KeyMap` / `flatui.KeyGroups` | `cmd/flat-tree`, `cmd/flat-workspace` |
| Pagination state | `flatui.Paginator` | `cmd/flat-filter` |
| Progress bar | `flatui.Progress` | `cmd/flat-progress` |
| Loading animation | `flatui.Spinner` | `cmd/flat-spinner` |
| Countdown / stopwatch state | `flatui.Timer`, `flatui.Stopwatch` | `cmd/flat-timer` |
| Click regions | `flatui.ZoneMap` | `cmd/flat-zones`, `cmd/flat-spike` |
| Modal overlay | `layout.NodeBase{Overlay: true}` | `cmd/flat-docker` |
| Clickable tab strip | `flatui.TabBar` | `cmd/flat-docker` |
| Basic card layout | `flatui.CardLayout(children...)` as `Frame.Root` (a plain `layout.Col` with Card's look; fills the frame); string frames: `flatui.Card`, `flatui.CardBodyWidth`, `flatui.CardBodyHeight` | most samples |
| Styled local composition | Lip Gloss v2 + `flatui` styled methods | `cmd/flat-style`, `cmd/flat-workspace` |
| Flexbox-style frame tree | `flatui/layout` (`Row`, `Col`, `Text`, `Spacer`) | `cmd/flat-layout`, `cmd/flat-docker` |

## Layout Engine

`github.com/lunguini/flatte/flatui/layout` is a flexbox-style engine for
building a whole frame as a tree of nodes, solving it once, and reusing the
solved rectangles for hit-testing. Import it as `layout`.

### The Node contract

Every visual thing is a `layout.Node` with two methods:

```go
type Node interface {
	Size() (w, h Size) // constraints handed to the parent's distribution
	Render(r Rect) string // draw inside the already-solved rect
}
```

`Size` declares intent per axis; `Render` receives the exact `Rect` the parent
assigned and draws only inside it. A leaf may under-fill its rect; the
compositor clips overflow and leaves uncovered parent pixels visible. `Render`
never chooses its own position or size. Concrete nodes embed `NodeBase` for
shared geometry and add their own fields.

### NodeBase fields

| Field | Type | Meaning |
|---|---|---|
| `W`, `H` | `Size` | Per-axis constraint (default `Auto`). |
| `Pad` | `int` | Inner padding on all sides; explicit padding replaces GUI defaults. |
| `ItemPadding` | `bool` | Give a Row/Col GUI item insets (8pt horizontal, 4pt vertical) when default padding is enabled; explicit padding or NoPadding overrides it. Terminal sizes stay unchanged. |
| `PanePadding` | `bool` | A pane body's inset (a list under a `kit.PaneHeader`): one layout step on every side in a GUI, so the first row sits as far from the header as from the sides; one column left and right in a terminal. `PadTop`/`PadRight`/`PadBottom`/`PadLeft` replace only their own side; `Pad` replaces every side. |
| `NoPadding` | `bool` | Disable GUI default padding for this node; explicit `Pad*` still applies. Terminal layout is unchanged. |
| `PadTop`/`PadRight`/`PadBottom`/`PadLeft` | `int` | Per-side padding added on top of `Pad` (inside the border) — for asymmetric insets like "header rows + left pad only". |
| `Gap` | `int` | Space between children (containers). |
| `Bordered` | `bool` | Draw a rounded border; adds one inset cell per side. Shorthand for `Box{Border: BorderRounded}`. |
| `Overlay` | `bool` | Treat this node as a centered overlay layer (see below). An overlay does not size its parent. |
| `Anchor` | `string` | For an `Overlay`: place it just below the node with this ID, left-aligned, above it when there is no room, inside the frame (dropdowns, context menus). An anchor not laid out centers it. |
| `Beside` | `bool` | With `Anchor`, place the `Overlay` beside the anchor instead of below it: top-aligned, on its right, on its left when only that side has room (else the side with more), inside the frame, at its own height (a completion list's documentation). |
| `Over` | `bool` | With `Anchor`, place the `Overlay` over the anchor instead of below it: centered on it across, level with its top, at its own size, inside the frame (a title bar search field opening into its results). `Beside` wins. |
| `At` | `*Point` | For an `Overlay`: place its top-left at this point (columns and lines, fractional in a window, rounded down in a terminal) from the frame's top-left, or from the `Anchor`'s when it is laid out; kept inside the frame (a dragged item under the pointer, a preview over part of a pane). Placed on a laid-out `Anchor`, `Grow` and `Auto` share the anchor's size, so `Grow(1)` covers it in the frame being drawn. |
| `Tooltip` | `string` | Help text a window shows while the pointer rests on the node (the innermost one with a tooltip): a raised bubble the window draws near the pointer after about 0.6s, hidden by a press or moving off; the terminal ignores it. |
| `Access` | `Access` | What the node is to a screen reader (VoiceOver), where its kind does not say: `Role` (`AccessRow`, `AccessTab`, `AccessTabGroup`, `AccessList`, `AccessMenu`/`AccessMenuItem`, `AccessGroup`, `AccessHidden`, or a control role), `Label`, `Value`, `Selected`, `Checked`, and a tree row's `Level`, `Expandable`, `Expanded`. Usually none: see [Accessibility](#accessibility). The terminal ignores it. |
| `ID` | `string` | Record this node's solved rect under `ID` for hit-testing. |
| `Chrome` | `func(Rect) string` | Custom container decoration (styled border, background, title) painted under the children in place of the default `Pad`/`Box` fill; layout inset still comes from `Pad` and the border. Terminal-only: prefer `Box` when it can say what you need. |
| `Box` | `Box` | Semantic decoration: `Border` (`BorderNone`, `BorderRounded`, `BorderNormal`), `BorderColor`, `Background`, `Selected`, `Round`, `Title`, `TitleStyle`. A border adds one inset cell per side; `Box.Border` wins over `Bordered`. `Background` is behind the content: leaf cells without their own background keep it. `Selected` makes a window highlight the node; the terminal adds nothing (the app's markers show selection). `Round` asks a window to round a background's corners (a pill when one line tall); the terminal draws it square. `Title` labels a border: the terminal writes ` Title ` in `TitleStyle` into the top rule, a window sets it in the stroke. `Fill` (`FillSurface`, `FillField`, `FillSeparator`) is a background by theme role when `Background` is nil: a window paints the current theme's color and follows the light/dark switch; terminals ignore it. Give a `FillSeparator` node a hairline size such as `Points(1)`. |

The native window supplies default inner spacing: 8pt horizontally and
4pt vertically for buttons, toggles and non-bare inputs; 12pt on every
side for bordered or background-filled Rows/Cols. Plain structural nodes,
labels, images, backdrop tiles, bare inputs and sliders keep their geometry.
Any nonzero `Pad`/`Pad*` replaces the defaults as a whole; `NoPadding: true`
requests zero default inset. Fixed sizes remain the outer size, and input
carets and text sit inside the padded bezel while clicks target the full
control. Custom point backends opt in with `layout.Metrics.DefaultPadding`;
terminal rendering and sizing are unchanged.

Regular native buttons, toggles and single-line non-bare inputs have a 32pt
minimum Auto height, shared through `window.Theme.ControlHeight`. Larger
text grows the control; explicit `H` remains authoritative. Auto icon buttons
are square. Set a negative theme ControlHeight to disable the minimum;
custom point backends enable it with `layout.Metrics.ControlHeight`.
Bare inputs and multiline inputs retain their own height rules.

### Size kinds

| Constructor | Kind | Meaning on the main axis |
|---|---|---|
| `layout.Auto()` | `SizeAuto` | No explicit claim; measurable nodes report their natural size instead. |
| `layout.Fixed(n)` | `SizeFixed` | Exactly `n` cells. |
| `layout.Grow(w)` | `SizeGrow` | Weighted share of leftover space; `w` is the weight relative to sibling grows. |
| `layout.Points(n)` | `SizePoints` | Exactly `n` points in a window; a terminal reads it at a nominal 8×16pt cell (`PointsPerColumn`, `PointsPerLine`), rounding up — `Points(200)` is 25 columns. For layouts designed for a window. |
| `layout.Steps(n)` | `SizeSteps` | `n` layout steps, the unit of `Pad` and `Gap`, alike across and down in a window (`Metrics.Step`, so density restyles it); a terminal reads a step as a cell. Where a column and a line differ, room that should look equal on every side in a window takes `Steps(n)` across and `Steps(n).Cells(1)` down (a card's inset). |
| `s.AtMost(points)` | any | Caps an exact length (`Fixed`, `Points`, a token) at `points` points: `layout.Fixed(84).AtMost(520)` is 84 columns but never wider than 520pt in a window, whatever its font's column width. A terminal reads the cap at the nominal cell (520pt is 65 columns), so apply it only where `RenderContext.Graphical` to keep a terminal's width. `Auto` and `Grow` ignore it, except an aspect `Image`'s Auto height (`Aspect`). |
| `s.Cells(n)` | any | Its length in a terminal is `n` cells, whatever it is in a GUI: `layout.Points(1).Cells(0)` is a hairline a terminal leaves out, `layout.Points(10).Cells(1)` a half-step gap that is a whole line in a terminal. `Cells(-1)` takes it off. |

`SizeContent` is produced internally when an `Auto` axis measures natural
content (e.g. `Text`); callers do not author it. On the cross axis, anything but
`Fixed` stretches to fill the parent — pin a hit target's cross axis with
`Fixed` when it must be exactly content-sized.

`Grow` weight has a second meaning for overlays: `Grow(0.6)` sizes the overlay
to 60% of the viewport on that axis, while `Grow(1)` (weight >= 1) fills the
whole viewport.

### Containers and leaves

| Node | Role |
|---|---|
| `layout.Row{Children: ...}` | Distribute children horizontally (main axis = width). |
| `layout.Col{Children: ...}` | Distribute children vertically (main axis = height). `Rows: &layout.Rows{Count, Height, Row, Keep}` adds rows after `Children` that are built only when in view. See [Long pages](#long-pages). |
| `layout.Fit{Preferred: ..., Fallback: ...}` | Use `Preferred` when its measured width fits the assigned width, else `Fallback`. A points backend measures text in its active font; a cell backend measures cells. `Measure`, when set, supplies a separate tree for the width decision while `Preferred` remains the laid-out tree. Put IDs on nodes inside each branch. Only the chosen branch is laid out, including its overlays. `MinWidth` (e.g. `Points(80).Cells(10)`) is the least width `Preferred` needs as well: it lets a `Preferred` that grows fit (one that grows without it always falls back), and drops a truncating one when it would be too short to read. |
| `layout.Label{Text: ..., Style: ...}` | Leaf of plain text with a semantic `TextStyle` (role + overrides); auto-sizes to it. Prefer it to `Text` for app text. `Wrap: true` wraps it by words at its width (cells in the terminal, the font in a window): it fills an Auto width, and its Auto height is the wrapped line count at the width it gets. `Align: layout.AlignStart`, `AlignCenter`, or `AlignEnd` aligns each line inside the label, including wrapped lines. `Runs: []layout.Run{{Text, Style, ID}, ...}` makes it rich text (replacing `Text`; a run with a zero `Style` takes the Label's), wrapping across runs. A run's optional `ID` makes its visible glyphs a mouse target; `MouseEvent.Target` is that ID and `TargetRect` is the fragment hit. `Selectable: true` lets a window user drag-select it and copy with ⌘C — the window draws the selection; the app still gets the clicks. `HoverFg: color` opt-in tints the entire named label, including runs, toward that color while hovered in a window; nil preserves run colors and the terminal ignores it. `Reserve: []layout.Run{...}` makes an Auto-width label at least as wide as each of those texts would be (a zero-`Style` run in the label's), measured by the host's font, while it shows its own: a column of rows' names, so what follows them lines up. |
| `layout.Icon{Name: ..., Text: ..., Style: ...}` | A small symbol: the terminal shows `Text` in `Style`; a window draws the named shape (`IconChevronRight`, `IconDisclosureClosed`/`Open`, `IconDot`, `IconCircle`; `IconBlank` draws nothing — terminal-only decoration) in the same columns. Larger symbols — `IconCheck`, `IconClose`, `IconPlus`, `IconMinus`, `IconSearch`, `IconGear`, `IconInfo`, `IconWarning`, `IconError`, `IconArrowUp`/`Down`/`Left`/`Right`, `IconEllipsis`, `IconFolder`, `IconFile` — are 0.7 of a line, centered: give them two columns (`"✓ "`). `IconChevronLeft`/`Up`/`Down` match `IconChevronRight`. Media and app shapes: `IconPlay`, `IconPause`, `IconPrevious`, `IconNext`, `IconShuffle`, `IconRepeat`, `IconRepeatOne`, `IconSpeaker`, `IconHome`, `IconHeart`/`IconHeartOutline`, `IconClock`, `IconEqualizer`, `IconLibrary`. IDE shapes for pane toggles: `IconTerminal` (a prompt), `IconPanelBottom`, `IconSidebarLeft`, `IconSidebarRight`; `IconSparkle` (✦, an assistant or agent), `IconAsterisk` (✻, an eight-pointed asterisk, another agent's mark), `IconLightBulb` (a hint or quick fix; 💡 in a terminal), `IconReplaceAll` (two lines and an arrow down to a bar: replace every match; ⇊ in a terminal), `IconHexagon` (a hexagon's outline: a mark with no direction; ⬡ in a terminal), `IconPuzzle` (a puzzle piece: an extension or plugin; ⧉ in a terminal), `IconFolders` (two folders, one behind the other: a workspace; ❐ in a terminal). File-type marks for a file's row or tab (`IconFile` stays the fallback): `IconMarkdown` (M↓), the monograms `IconGo`, `IconJavaScript`, `IconTypeScript`, `IconPython`, `IconRust`, `IconBraces` (data), `IconSliders` (config), `IconImage`, `IconContainers` (a container recipe), `IconHammer` (a build recipe), `IconCertificate` (a license or lock file), `IconBook` (a README), `IconGit`, `IconText`, `IconVue`, `IconSvelte`, `IconAstro`, `IconReact`, `IconCode` (`</>`), `IconHash` (a style sheet), `IconDatabase`, `IconCup` (Java), `IconKotlin`, `IconC`, `IconCPP`, `IconCSharp`, `IconGem` (Ruby), `IconPHP`, `IconSwift`, `IconLock`, `IconKey`, `IconFont`, `IconFlask` (a test); a tree's folders `IconFolderClosed`/`IconFolderOpen` (filled) and its actions `IconExpandAll`, `IconCollapseAll`, `IconTarget`. Color them by kind with the hues `ColorBlue`, `ColorCyan`, `ColorGreen`, `ColorYellow`, `ColorOrange`, `ColorRed`, `ColorPink`, `ColorPurple`, `ColorSlate` (`kit.ListRow.IconColor`, `kit.Tab.IconColor`), seen on every surface of every theme and quieter than the status colors; `kit.Icon` spells each in a terminal (`M↓`, `GO`, `{}`, `§`…). `IconOutline` is a short indented list (a document's outline, a file's definitions; `⊢` in a terminal). Names are shapes; the app decides what they mean. `IconNone` draws `Text` everywhere. |
| `layout.Image{Source: img, Text: ..., Fit: ..., Aspect: true}` | A window draws `Source` (`ImageContain`, `ImageCover`, `ImageStretch`), one pixel to a point on Auto axes. Terminals always compose the half-block cell fallback (two vertical pixels per cell); `Run` overlays a real PNG image in kitty, Ghostty, WezTerm, and Warp when their environment identifies the Kitty graphics protocol and the full content box is visible. The terminal renderer assumes 8×16 pixels per cell when scaling PNGs and deriving aspect height. With `Aspect: true`, an Auto height is derived in the same layout pass from the solved width and the source's pixel ratio, so `Image{Source: img, Aspect: true, W: layout.Grow(1)}` fills its column at the picture's own height; `H: layout.Auto().AtMost(360)` caps that height (360pt, 23 lines in a terminal). An Auto width keeps the `Text` size, so give such an image `Grow(1)`, `Fixed` or `Points` on `W`. Without `Aspect`, Auto sizing stays based on `Text`; size art explicitly with terminal cells or `Points` for a window. Set `FLATTE_IMAGES=cells` to keep only cell output; images are also disabled inside tmux and `screen`. `ASCII`/`NoTTY`, a missing source, or a box narrower than two cells shows `Text`, subtle and wrapped — use it as the description. Fully transparent pixels leave the cell half unpainted. Keep images in state: a window reads `Source` once, so give a new image to change it. |
| `layout.Button{Label: ..., Default: ..., Disabled: ..., Focused: ...}` | A push button: `[ Label ]` in the terminal (bold when `Default`, label reversed when `Focused`, subtle when `Disabled`), a native bezel in a window (the accent when `Default`). `Chevron: layout.IconChevronDown` (or `Up`, while its menu is open) ends a label button that opens a menu: ` ▾` after the label in a terminal; in a window a stroked chevron `layout.MenuChevronPoints` wide in a slot of its own: its ink the control inset from the right edge, as the label's is from the left, and the same inset after the label, so it sits centred between them; the label starts at its inset however wide the button is (a macOS pop-up button's). A composed control (a row of an icon and a label that opens a menu) ends with `kit.MenuChevron(up, color)` (the chevron in a slot of its own, its ink as far from the label as from the right edge, and as far from that edge as a leading `kit.Icon`'s ink from the left) in a Row with a step's `Gap` and the same padding on the right as on the left. |
| `layout.Toggle{Kind: ..., Label: ..., Checked: ...}` | A checkbox (`[x]`), switch (`[ ●]`/`[○ ]`), or radio button (`(•)`), with its label; native indicators in a window. One-of-many for radios is the app's. |
| `layout.Slider{Value: ..., Fill: ...}` | A 0..1 value on a track: `━━━●───` in the terminal, a native slider in a window; fills the width on Auto. `ValueAt(x, width)` maps a terminal press or drag; a window sends `MouseEvent.Value` (see Inputs and the cursor). `Steps` (above 1) makes it stop at that many even values: `ValueAt` and `Stop(v)` (the stop's index) snap, the knob draws snapped, and a window marks each stop with a small dot on the track. |
| `layout.Meter{Value: ..., Fill: ..., Track: ...}` | A horizontal gauge filled to `Value` (0..1): `█`/`░` cells in the terminal, a native bar in a window; fills the width on Auto, one line tall. |
| `layout.Input{Value: ..., Caret: ..., Focused: ...}` | One-line field: shows a value and caret (usually from `TextField.Layout`); fills the width, one line tall. The focused Input places the cursor. `Multiline: true` makes it a text area (usually from `Textarea.Layout`): `Wrap` soft-wraps, `SelStart`/`SelEnd` select bytes (shown in `SelectionStyle`, reverse video when zero), `OffsetX`/`OffsetY` are the widget's scroll, and its Auto height grows; `H: Fixed(n)` is n lines in either host (a window adds a field's room above and below). |
| `layout.Rule{}` | A horizontal line: `─` in the terminal; in a window it paints a hairline through its one-line height. `Hairline: true` makes the window height 1pt (about a pixel) and still takes one terminal row. |
| `layout.ScrollBar{Offset: ..., Visible: ..., Total: ..., Color: ...}` | Where a scrolled window is: `█` thumb on `░` track in the terminal (blank when everything fits), a thin native thumb in a window. One column wide, fills the height. |
| `layout.Text{String: ...}` | Leaf carrying a pre-rendered (ANSI) string; auto-sizes to it. The escape hatch for anything the primitives don't cover. `Caret: &layout.Caret{X, Y}` puts a text caret at a content cell (code editors, terminal emulators): a blinking bar in a window, the hardware cursor in a terminal; the last visible caret in paint order wins. `Carets: []layout.Caret{...}` adds further carets for multi-cursor editing: a window draws each as the same blinking bar (`layout.CaretOp` in the scene); a terminal has one cursor and ignores them, so style those cells yourself. `OffsetY` (0–1) draws the text that fraction of a line higher in a window, clipped, with one more line of `String` showing below: smooth scrolling (terminals ignore it). `Face: layout.FaceTerminal` sets the grid in the theme's terminal type instead of code's (see [Grid faces](#grid-faces)). `Below: map[int]layout.Node{i: n}` lays a node out under line `i` of the grid in a GUI (a picture under the line that names it), the lines after it moving down. `Bands: []layout.Band{{From, To, Col, Pad, Fill}}` draws rounded boxes behind ranges of lines in a GUI, under the cells (a code block in a Markdown editor), from column `Col` reaching `Pad` points further left and `Rise` points above the first line (into room left under the line before with `Below`); terminals ignore them. `Scale: []float64{...}` zooms lines of the grid in a GUI, so one grid mixes sizes, `ScaleFrom` keeping a gutter at size 1 (see [Mixed line sizes](#mixed-line-sizes)). `Prose: []layout.ProseLine{...}` sets lines in the UI font at measured points (see [Prose lines](#prose-lines)). |
| `layout.NewSpacer()` | Leaf that grows on both axes; `.WithBackground(c)` fills it. |
| `layout.Scroll{OffsetY: n, Child: ...}` | Shows `Child`, laid out at its natural height, through a window starting at row `OffsetY` (set `OffsetUnit` to a row size such as `layout.MenuRowSize()` when rows differ from text lines), plus `OffsetPoints` in a window (with `ScrollX: true`, its natural width too, from column `OffsetX`). With an Auto `H` and `MaxH` (an exact Size, e.g. `Fixed(rows)`), as tall as its child up to `MaxH`, then scrolling: a popover's content. See [Scrolling](#scrolling). |

### Solving a frame

The simplest path is to return the tree and let the runtime solve it:

```go
func View(s *State, _ flatte.RenderContext) flatte.Frame {
	return flatte.Frame{Root: s.tree()} // composed at the terminal size
}
```

With `Frame.Root` set, the runtime composes the tree at the terminal width
and height (alt screen) or at the root's own height (inline), ignores
`Content`, and fills `MouseEvent.Target` with the ID of the topmost ID'd node
under the pointer (and `TargetRect` with that node's solved rect) — so `View`
needs no size bookkeeping and `Handle` needs no hit-test solve. Before
painting, it delivers a `LayoutEvent` whenever the solved rects changed (see
[Geometry in state](#geometry-in-state)). `flatest.Driver` does all of this the
same way, at its width and the last `ResizeEvent` height. To preview one frame
outside a driver, use `flatte.ComposeFrame`; a host that owns app dispatch
should drive it through `Session.Step`.

Call the solver yourself when you need the geometry somewhere else:

| Call | Returns | Use |
|---|---|---|
| `layout.Compose(root, w, h)` | `Composition{Frame, Rects, Diagnostics}` + `HitTest(x, y)` | One solve+paint walk with hit-testing in paint order: children beat parents, overlays beat the base, and an overlay area with no ID'd node absorbs the hit (returns `""`). |
| `layout.ComposeWithColorProfile(root, w, h, profile)` | Same `Composition` | Use for manual terminal composition when `layout.Image` should select its `Text` fallback on `colorprofile.ASCII` or `colorprofile.NoTTY`; colored profiles keep RGB for the terminal renderer to map. `Frame.Root` gets the output profile from the runtime automatically. |
| `layout.SolveAndCompose(root, w, h)` | `(content string, rects map[string]Rect)` | The frame path: one pass distributes rects and paints leaves into a cell buffer, so geometry and pixels cannot drift. Put `content` in `flatte.Frame`; keep `rects` for hit-testing. |
| `layout.Solve(root, w, h)` | `map[string]Rect` | Geometry only, no painting. Run it from event-time reflow to prepare hit-testing before the next event. |
| `layout.SolveWithDiagnostics` / `SolveAndComposeWithDiagnostics` | rects/content plus duplicate-ID reports | Opt-in diagnostics for repeated non-empty IDs; existing calls retain last-ID-wins behavior. |

`Rect` (`layout.Rect`, aliased as `flatui.Rect`) is `{X, Y, W, H}` in absolute
frame cells, with `Contains`, `Inset`, and `Intersect`.

Both solve paths return empty content/geometry for a non-positive viewport.
Negative/extreme padding and intrinsic sizes saturate, and composition clamps
padding to the resolved rectangle before calling Lip Gloss.

### Overlays

Set `Overlay: true` on a node (or a container) to make it a centered layer. It
is skipped in the base distribution, then composed on top: its rect is cleared
and the node is recursed so descendants still get rects recorded. Overlay axis
size comes from `Fixed`/`Content` (exact, clamped to the viewport), `Auto`
(fills the viewport), or `Grow` (viewport fraction, per the weight rule above).
`Anchor` and `At` place it instead of centering it (see the field table). An
overlay whose root `Box.Background` is `color.Transparent` is see-through: its
layer is not cleared, so the page shows around what it draws and under its
translucent fills (an overlay with its own background or border paints just
that surface).
`layout.Overlay(base, layer)` is a lower-level string compositor for tiny local
blocks. Prefer an overlay node when composing an app frame.

### Scrolling

`layout.Scroll` shows a child taller than the space it gets. Its inner box
(inside `Pad`/`Bordered`) is the window, and the child is laid out at its
natural height behind it: a `Fixed` height is exact, measured content is at
least the window (so wrapping a layout that fits changes nothing), and
`Grow`/`Auto` is the window. Painting and hit-testing are clipped to the
window, so rows scrolled out of view are neither drawn nor hittable. Overlays
inside a Scroll stay centered on the frame.

The offset is app state. Rects of nodes inside a Scroll arrive shifted by the
offset (rows above the window have negative `Y`), and the content size is the
child's own rect, so give the Scroll and its child IDs and clamp with the same
rule the layout paints with:

```go
layout.Scroll{
	NodeBase: layout.NodeBase{ID: "log"},
	OffsetY:  s.logY,
	Child:    layout.Text{NodeBase: layout.NodeBase{ID: "log.content"}, String: s.log},
}

case flatte.MouseEvent:
	if ev.Button == flatte.MouseWheelDown && ev.Target == "log.content" {
		s.logY = layout.ClampScroll(s.logY+3, s.rects["log"].H, s.rects["log.content"].H)
	}
case flatte.LayoutEvent:
	s.rects = ev.Rects
	s.logY = layout.ClampScroll(s.logY, s.rects["log"].H, s.rects["log.content"].H)
```

In a window, `OffsetPoints` scrolls that many points further on top of
`OffsetY`'s lines (the sum is clamped the same way), for smooth scrolling;
terminals ignore it. A window's rects in cells are rounded down, so clamp
there in points: `LayoutEvent.Line` is the window's line height (what
`OffsetY` and `MouseEvent.Scroll` count), and the content's end is
`(PointRects[content].H - PointRects[view].H) / Line` lines.

`LayoutEvent.Frame` is the whole frame's size in cells (and `FramePoints` in
points, windows only), for the main window and every secondary one, so an app
reads a window's size without giving its root an ID. A window under
`HideTitleBar` drags from a press on nothing, and a node that fills the whole
frame (such a root) counts as nothing, so an ID on the root does no harm.

Clamping in state matters: an offset left past the end makes scrolling back
appear stuck. Put chrome (borders, padding) on a wrapping container so the
Scroll's rect is exactly its window. To keep a row visible, compare its
content-relative position (`row.Y - content.Y`, the same at every offset) with
the offset and window height. A whole page scrolls the same way, with a Scroll
as the root. `layout.ScrollToShow(offset, viewport, start, end)` is the nearest
offset that shows a range. `ScrollX: true` scrolls sideways as well: the child
keeps its natural width and `OffsetX` is in columns; sideways swipes arrive as
`MouseWheelLeft`/`MouseWheelRight`. `cmd/flat-scroll` shows panes; `cmd/flat-landing` shows a page.

### Long pages

A `Scroll` paints only what is in view, but every row in `Children` is still
built and measured each frame. That is fine for some hundreds of rows. For
more, give the `Col` its rows by index:

```go
layout.Scroll{OffsetY: s.scroll, Child: layout.Col{
	NodeBase: layout.NodeBase{ID: "content", W: layout.Grow(1)},
	Children: []layout.Node{header(s)}, // optional: laid out before the rows
	Rows: &layout.Rows{
		Count:  len(s.files),
		Height: func(i int) layout.Size { return layout.Points(24).Cells(1) },
		Row:    func(i int) layout.Node { return fileRow(s.files[i]) },
		Keep:   []int{s.cursor},
	},
}}
```

The frame is the one the same nodes in `Children` give: scroll position, the
content's height, clicks and tooltips included. `Row` is called for the rows in
view; `Height` for every row, every frame, so it should only look at state. The
height it gives replaces the row's own `H`, and rows may differ. For a row whose
height is not known (wrapped text), return `layout.Auto()`: that row is built
and measured every frame, in view or not, so nothing jumps, and the page costs
as much as it has such rows.

A row out of view is not in the frame: it has no rects, and an `Input` or an
overlay in it does nothing. `Keep` lists rows laid out wherever they are: the
selected one (its rect in `LayoutEvent` says how far to scroll to reveal it, as
does a match to jump to), one being dragged or edited, the section headers a
sticky header follows. `OffsetPoints`, `ScrollBar` and `ClampScroll` work as
with `Children`. The `Col` fills its width unless `W` is set.

### Text roles

`layout.TextStyle{Role: ...}` says what text is for; the backend decides how
it looks. Roles are `TextBody` (default), `TextTitle`, and `TextSubtle`;
`Fg`, `Bg`, `Bold`, `Italic`, `Underline`, and `Strikethrough` override the
role. `Size` sets the font size in points in a window (0: the role's size;
lines grow to fit it); terminals ignore it. `Font` sets the text in a font
family by name in a window ("": the role's; a family the system lacks falls
back), as a font picker shows each family in itself; terminals ignore it. `TextStyle.Render(s)` is the terminal look, and `flatui.Title` /
`flatui.Subtle` are those roles for string frames, so both paths match.

The design-system roles add `TextCaption` (upper case in every host,
small, semibold, muted, tracked out by `Type.Caption.Tracking` in a
window: pane titles, section and group captions — titles, row labels and
buttons stay as written), `TextMeta` (paths, counts, a row's second line), `TextStrong`,
`TextPageTitle` and `TextCode` (code outside an editor — a completion's
names and signatures: a window sets it in the theme's code font,
`window.Theme.MonoFont`, at the code size; a terminal as body text), and `TextStyle.Color` names a color by role
(`ColorSecondary`, `ColorMuted`, `ColorAccent`, `ColorOnAccent`,
`ColorSuccess`, `ColorWarning`, `ColorDanger`, `ColorInfo`, …).
`TextStyle.Look(palette, typeScale)` is where every host decides these
(a `TextLook`: the style with its role's size, weight and color filled
in, plus `Tracking` and `Upper`); a renderer of your own calls it rather
than re-deciding the roles. Box fills by
role follow the same palette: `FillCanvas`, `FillChrome` (headers,
sidebars), `FillContent` (where work is read), `FillRaised`, `FillAccent`,
`FillSelection` / `FillSelectionInactive` (`FillSelectionRaised` for a row
selected on a raised card in a pane without focus), `FillPressed`, the status tints,
`FillCurrentLine`, `FillMatch` and the diff fills. `FillGlass` is white
glass for controls on a translucent window's chrome (side bar buttons, a
title bar field): 80% white on a light palette (`GlassLight`), an 8% white
wash on a dark one (`GlassDark`). `FillBorder` is the control border, a
neutral mark that does not read as focus. `FillShade` is a wash of white for
a pane's body (85% on a light palette, `ShadeLight`; 5% on a dark one,
`ShadeDark`), so the pane and its header rise off the window ground as an
island, a translucent window's blur too. `FillTint` (the palette's `Tint`)
is a quiet wash that shapes a group on any surface without an outline —
darker than what is under it in light, lighter in dark: `kit.Section`'s
cards, and filled controls at rest.
`FillInactive` (the palette's `Inactive`) is a wash that sets back what is
not current, over any surface: gray on a light palette, a lighter gray on a
dark one. Lay a wash over a box's own fill with `Box.Wash`: a second box of
the same shape in a window, composed into the cell background in a
terminal.

**Rule: background tabs are set back.** In every tab strip the shown tab
keeps its surface and the others carry `Box.Wash: FillInactive`, so which
tab is shown reads from the background as well as the accent edge and the
text weight. `kit.Tabs` does this for you, on a `Ground` or not; a strip
built by hand follows it too.

### Themes

`theme.Default()` is Flatte's design system as data: a light and a dark
`theme.Palette` (surfaces, text levels, accent, focus, selection, status,
diff, syntax and ANSI colors) and the shared scales — `Type`, `Space`
(4…32pt), `Size` (row 24, control 28, bar 36, header 44, icon 16), `Radius`
(6, 8, 12), `Stroke`, and `Controls` (filled, the default, or outlined). Seeds change the identity in one step and keep every pair
readable:

```go
teal := theme.Pair{Light: theme.Hex("#0e7468"), Dark: theme.Hex("#4fd1c0")}
t := theme.Default().With(theme.Seeds{Accent: &teal, Density: theme.Compact, Roundness: theme.Square})
if problems := t.Check(); len(problems) > 0 { /* a pair below 4.5:1 (3:1 for outlines and focus) */ }
flatte.Run(ctx, app, flatte.WithTheme(t))
```

Built-in color schemes ship beside the default: `theme.Builtin()` lists
them in a chooser's order (`Named{Name, Summary, Theme}`, Flatte's own
first: `flatte`, `solarized`, `gruvbox`, `catppuccin`, `islands`, `neon`, `cyberpunk`, `blue`) and
`theme.ByName("gruvbox")` finds one (case-blind; `""` is Flatte's own).
`Palette.Accent` is the accent as text and edges (links, headings, the
current tab's edge, a caret, a slider's or meter's fill);
`Palette.AccentFill` is it behind a label or mark (`FillAccent`: a primary
button, a chosen segment, a checked toggle), with `AccentHover` its hover
and `OnAccent` the label. Duet uses separate turquoise fills and pink edges. In single-accent themes the fill is derived from the accent. Where white
cannot read on a light accent (a dark palette's), the same hue a step
deeper and more saturated carries a white label; a grey or warm (orange to
yellow) accent, which would turn muddy, keeps a near-black one.
`Palette.Fill()` is the fill, or `Accent` for a palette built field by
field without one.
A palette may also carry two window effects, zero (off) in every theme
except `neon` and `cyberpunk`. `Palette.Glow`, a translucent color a window lights the focus
ring, a focused field and a bar caret with (a soft shadow around the edge,
never over text), and `Palette.AccentEnd`, where a primary button and an
accent `Box.Edge` fade to from `AccentFill` (the edge from `Accent`) along their length (CoreGraphics
and canvas gradients; a terminal draws the solid accent). `Check` reads
`OnAccent` on `AccentEnd`; seeding an accent with `With` turns the glow
into it and the fills solid. A scheme sets them with `SchemeColors.Glow`
and `AccentEnd` (the fade shifted until `OnAccent` reads along it), and
seeds with `Seeds{Glow: &pair, AccentEnd: &pair}` (applied after
`Accent`; a zero color turns one off).
A long list of choices reads best as a searchable dropdown:
`flatui.Select.SetSearchable(true)` puts a query field atop its popup
(`Edit(key)` types into it; the highlight, `Confirm` and clicks work on
the options shown) and widens the popup to 220pt so the query has room
beside the names. The popup is a `kit.Popover` (the one menu recipe: a
raised panel, rows inset, the query bare over a hairline with a search
icon); a window checks the chosen option and fills the highlighted row (a
terminal marks it `> `). A narrow `kit.Segmented`'s popup is the same
recipe.
Seeds apply on top. A scheme of your own is a `theme.Scheme` — the
surfaces, text shades, accent, statuses and syntax colors you choose per
appearance — and `Scheme.Theme()` derives the rest (accent family, tints,
selection, diff fills, ANSI) and shifts any text color that falls short of
`Check` in lightness, only as far as needed:

```go
th, ok := theme.ByName(settings.Theme) // or theme.Scheme{Light: …, Dark: …}.Theme()
if !ok { th = theme.Default() }
s.theme = th.With(s.seeds) // an app accent is reported by Check, not corrected
```

#### Visual language

The default theme follows a few rules that keep apps quiet and modern;
follow them when composing beyond the kit:

- **Surfaces rise by tint, not outlines.** Ground (`FillCanvas`/`FillChrome`)
  → island (`FillContent`, or `FillShade` over a translucent ground) →
  group (`FillTint`) → popover (`FillRaised` + shadow). A border marks an
  input's focus, never a container.
- **A hairline only parts things on one surface** (a field from its
  results, rows of one card); use `layout.Rule{Hairline: true}` or a
  `FillPressed` line, never `ControlBorder`.
- **Controls are filled and lighter; their chosen state is darker.** A
  field, a secondary button, a chip and a segmented control's options sit
  on `Lift` (`FillLift`): lighter than the surface in both appearances —
  white with a soft shadow on a light page, a light wash in dark — with
  no outline. Pressed and on states are pressed in: `Inset`
  (`FillInset`), darker in both; a segmented control's chosen option is
  the accent. An outline is only for focus (a ring in
  `Focus`) or where a control must stand out; `theme.ControlsOutlined`
  outlines them all. `Default` buttons and on-switches take the accent.
- **Row selection.** In a window, lists, trees, menus and selectable cards
  draw a 22–25% wash (`Palette.RowTint`) over the current surface. Active rows
  get a leading mark (`Palette.RowEdge`). Inactive rows use half the opacity
  and no mark. Set `design.HideSelectionEdge = true` on your `theme.Theme`
  to keep the wash alone. Neither choice changes layout or text selection.
  Themed terminals keep the opaque `SelectionActive` and `SelectionInactive`
  backgrounds, which stand off every surface by `theme.SelectionContrast`
  (1.6:1) and `SelectionInactiveContrast` (1.3:1). The wash is fainter: on
  the default theme's content 1.36:1 focused and 1.16:1 unfocused in light,
  1.62:1 and 1.25:1 in dark. `Check` holds the text on it and the leading
  mark (3:1) to their floors, not the wash itself. Set `SelectionActive` (or
  `SelectionInactive` alone) in your palette and windows draw that color
  instead of the wash; `Palette.RowFill(focused)` is the fill a window uses.
  Flatte uses Duet by default, pairing turquoise controls with pink
  focus and tab accents. `theme.ByName("duet")` still resolves to this palette.
  Choose `blue` for the previous accent. Try the switch under Structure → Setting in
  `flat-design`, or start it with `-selection-edge=false`.
- **Text reads at high contrast**: body text about 19:1 (light) and
  14.6:1 (dark) on content, secondary text above 9:1, code colors 7:1 or
  more, comments above 6.5:1, disabled text above 3:1; a seeded accent's
  function color is lifted to 7:1 for code.
- **Type carries hierarchy**: page title 22/28 semibold, title 15/22, body
  13/19, meta 12/16 secondary, captions 12/16 semibold muted in upper case,
  tracked +0.06em. Two weights (400, 600).
- **Spacing on a 4/8 grid** (`Space`), radii by size: 6 rows and badges, 8
  controls, tabs and panes, 12 popovers and cards.
- **Every dropdown is one recipe**: `kit.Popover` — raised, hairline
  edge, rows a step in, captioned groups, a bare search field
  over a hairline. A title bar field opens *into* its results (`Over`),
  never a box under a box.
- **States fade, they never get heavier**: a disabled control is its
  enabled self at about half strength (a tint fainter, its label faded);
  a destructive secondary button (`Style.Color: ColorDanger`) sits on the
  danger tint. Tooltips are raised layers like popovers. Outline
  disclosures are small chevrons; a table's cells sit inset like a list
  row's in a window.
- **Motion answers the user**: hover fades over 140 ms and press over
  80 ms; nothing moves on its own.

#### Grid faces

A cell grid (`layout.Text`) is set in a face: `layout.FaceCode` (the
default: `MonoFont` and `Type.Code`, the layout's own columns and lines) or
`layout.FaceTerminal` (`TerminalFont` and `Type.Terminal`, for embedded
terminals). The terminal face follows the code face until set: an empty
`TerminalFont` is `MonoFont`, a zero `Type.Terminal.Size` code's size, and a
zero `Type.Terminal.Line` the line a grid has at that size. A window measures
each face's cell and reports it in `LayoutEvent.Faces` (nil in a terminal,
where a cell is a cell); size the grid from its node's point rect in that
face's cells:

```go
// View
layout.Text{NodeBase: layout.NodeBase{ID: "term", W: layout.Grow(1), H: layout.Grow(1)}, String: screen, Face: layout.FaceTerminal}

// Handle
case flatte.LayoutEvent:
	if cell, ok := ev.Faces[layout.FaceTerminal]; ok {
		grid := cell.Cells(ev.PointRects["term"]) // columns × lines
		s.resize(grid.W, grid.H)
	} else {
		s.resize(ev.Rects["term"].W, ev.Rects["term"].H)
	}
```

Map a click the same way: over the grid's node, `m.Point()` is in code cells
from the node's cell rect, so the column is
`floor((px - float64(m.TargetRect.X)) * code.Column / cell.Column)` with
`code := ev.Faces[layout.FaceCode]` (lines likewise); a trackpad's
`ScrollLines` are code lines too (times `code.Line / cell.Line`).
A layout is delivered again when a theme changes a face's cell, even if no
rect moved. The scene carries the face on `CellsOp.Face`; `Metrics.Faces`
gives a points backend the cells (`Metrics.Cell(face)`).

A native window and the browser canvas draw the roles in the theme
(`theme.Default()` without `WithTheme`), following the system's light or
dark appearance; a terminal draws its cells in true color from the dark
palette only with `WithTheme` (without it, cells keep the terminal's own
colors). `RenderContext.Theme` and `RenderContext.Palette` carry the theme
to View for colors no role covers (a syntax or diff palette).

#### Mixed line sizes

`layout.Text.Scale` zooms lines of a cell grid in a GUI, so one grid can
mix sizes — a Markdown editor setting headings larger than the text, in the
same editable grid with the same caret:

```go
layout.Text{String: lines, Scale: scales, Caret: &layout.Caret{X: x, Y: y}}
```

Line `i` is drawn in the face's font at `Scale[i]` times the size, and is
that many cells tall with columns that wide; lines past the slice, and a
value that is not positive and finite, are 1. Carets (`Caret`, `Carets`)
follow their line's scale: a caret two columns into a line at 1.5 sits
three base columns in. The grid still fills its node's rect, so a taller
line leaves less room below it — a GUI stops at the rect, and an app that
pages or keeps the caret in view by line counts counts a scaled line as its
scale. `ScaleFrom: n` keeps each line's first `n` columns (a gutter of
line numbers) at size 1, centred in a taller line; its scaled columns start
after them. `Below` puts a node under a line: the line is followed by room
as tall as the node measures across the grid from `ScaleFrom` (an
`Image` with `Aspect` takes its height from that width), the node is laid
out there, its IDs recorded and hit like any node's, clipped to the
`Text`; `CellsOp.Row` counts the room. Auto sizes and terminals ignore
`Scale` and `Below` (every line one cell); a
terminal shows the difference another way, such as bold. In the scene the
zoom is `CellsOp.Scale` (a `*layout.LineScale`): `CellsOp.Cell(x, y, cell)`
gives a cell's rect and zoom and `CellsOp.Row(y, cell)` a line's top and
height, so a custom points backend draws scaled lines as the window and the
canvas do, and an app maps a click in points to a cell the same way.
`flatest.Options.Theme` gives a test driver the same theme.

#### Prose lines

`layout.Text.Prose` sets lines of a cell grid in proportional type in a
GUI (a Markdown editor's paragraphs), in the same editable grid with the
same carets: `Prose[i]`, when its `X` is not empty, places line `i`'s
columns from `ScaleFrom` at points (`X[c]` is column `ScaleFrom+c`'s left
edge from column `ScaleFrom`'s, the last value the last placed column's
right edge; columns past it follow at the cell width) and sets them in the
theme's UI font at the code size times the line's `Scale`, bold and italic
as their cells are, except the columns in `Code` (`[from, to)` ranges),
set in the grid's font as inline code is. Measure `X` with
`LayoutEvent.MeasureProse` (a `layout.ProseMeasure`; nil in a terminal):
it returns the x of every byte boundary of styled runs set exactly so
(`Style.Role: layout.TextCode` for code), so the app maps clicks, carets,
vertical moves and wrapping in points from the same numbers the window
draws. Keep it from Handle and call it from View too; a new theme delivers
a layout again. Carets, `Bands` and `Below` follow; terminals ignore
`Prose`. In the scene, `CellsOp.Cell` gives a prose cell's rect, and
`CellsOp.Prose(y)`, `InProse(x, y)` and `ScaleFrom()` say how to set it.

```go
// Handle
case flatte.LayoutEvent:
	s.measure = ev.MeasureProse
// View: a line's runs measured, then each column's x (gutter excluded)
xs := s.measure([]layout.Run{{Text: "Some "}, {Text: "bold", Style: layout.TextStyle{Bold: true}}}, 1)
code := layout.Text{String: grid, ScaleFrom: gutter, Prose: []layout.ProseLine{{X: xs}}}
```


`Palette.Syntax` colors keywords, control flow, types, type parameters,
functions, methods, variables, package names, parameters, properties,
built-ins, constants, numbers, strings, escapes and regular expressions,
format verbs, comments, documentation comments, TODO/FIXME markers, labels,
operators, punctuation, tags, struct tags, attributes, preprocessor directives,
annotations, headings and links. Package names derive from the secondary text
seed; the editor-specific roles derive from existing syntax and status seeds,
so built-in schemes need no extra colors. `Theme.Check` checks every syntax
color on the content, current-line and diff fills: 4.5:1, with a 3:1 floor for
comments and punctuation.

Density sets the spacing in a window: one `Pad` or `Gap` step is
`Space[1]` (8pt regular, 6 compact, 10 comfortable), controls and
`ItemPadding` rows are inset by `Space[0]`×`Space[1]`, and decorated panels
by `Space[2]` (`layout.Metrics.Insets` for other point backends). Terminal
padding stays in cells.

To restyle live (a settings dial), keep the theme in state and return it
from View: `Frame.Theme` overrides `WithTheme` from that frame on — every
host restyles (palette, fonts, spacing) and the frame that sets it is
already viewed in it; `nil` goes back to the app's theme.

```go
return flatte.Frame{Root: root, Theme: &s.theme} // s.theme = theme.Default().With(s.seeds)
```

Lengths that should follow density are tokens: `layout.RowSize()`,
`ControlSize()`, `TabSize()`, `BarSize()` and `HeaderSize()` read the theme's sizes in
points in a window (`layout.Metrics.Sizes`, a `theme.Sizes`) and one line
in a terminal; `IconSize()` is an icon's width (16pt regular, 14 compact;
two columns in a terminal), which `kit.Icon` and a `ListRow`'s glyph take.
Per density (Compact / Regular / Comfortable) the sizes are: row 22/26/30,
control 28/34/36, tab 32/36/40, bar 36/42/44, header 42/48/50, menu row 26/30/34, card inset 12/16/20, menu inset 4/6/8, and
`Sizes.ControlInset`, a control's label inset left and right (a button's,
a field's text, an item row's), 8/12/14: about 1.3 times the room
above and below the label (6.2/9.2/10.2pt around a 13pt line), never
twice it; `layout.ControlInsetSize()` is that inset as a width (a
column in a terminal), for content set as a control's label is (a
`kit.CardRow`'s). Bars keep 4pt and the header 7pt around a control.
Those are the heights at the default text. A window fits them to its body
font's line (`theme.Sizes.Fit`), so with larger interface text a row, a
control, a tab strip, a bar and a header are never shorter than the line
and the smallest margin around it (2, 8, 12, 16 and 22pt; a menu row 6):
18pt text makes a Compact row 28pt. Size by the token, not by reading
`Theme.Size`, which stays the design's. `layout.TextLineSize()` is one
line of that text (19pt by default), what a `kit.Chip` is as tall as;
`Fixed(1)` is a line of code, whose size is set apart.
`window.Options.Appearance` fixes light or dark instead of following the
system (Snapshot draws dark by default) while keeping the design's colors.

The same tokens set every component's spacing, by these rules, in points
(Compact / Regular / Comfortable); flat-design's Space & shape page shows
each with live samples, and the window module's
`TestSpacingRules` and `TestSpacingContainers` measure them from rendered
pixels in each density and look, and `TestSpacingCoverage` fails for a kit
component without a row; flat-design's `TestGalleryLayout` checks how they
line up with each other on every gallery page.

| Rule | Token | C / R / Cf |
|---|---|---|
| Step: a `Pad`/`Gap`, the gap control → caption, label → field, between grid rows | `Space[1]` | 6 / 8 / 10 |
| Boxed control (button, field, menu button, text area): text from its sides | `Sizes.ControlInset` | 8 / 12 / 14 |
| Trailing chevron (Select, menu button, `kit.MenuChevron`): its own slot, the same room from the label's end to its ink as from its ink to the edge | `Sizes.ControlInset` (a composed row: its side padding + 3pt) | 8 / 12 / 14 |
| Boxed control: room above and below its line, centered | (`Control` − line) / 2 | ≈6.2 / 9.2 / 10.2 |
| Text area: its first line's room from the top, at the side inset | as a single line's | ≈6.2 / 9.2 / 10.2 |
| Text area `H: Fixed(n)`: n whole lines, a single line's room below the last as above the first | n lines + 2 × room | |
| Boxless control (checkbox, radio, switch): side inset | none | 0 |
| Boxless control: glyph → label | step | 6 / 8 / 10 |
| Boxless control: height | its glyph or line, no control room | 19 at 13pt |
| Short box (chip, badge, segment in its track): text from its sides, line centered | step | 6 / 8 / 10 |
| Card: its rows' text from its sides (the card pads a step, a row carries a step; a specimen card pads its grid the same) | `Sizes.CardInset` (two steps) | 12 / 16 / 20 |
| Section card: rows from its edges, all four sides | step | 6 / 8 / 10 |
| Section card: its caption, over the card, at its rows' text | `CardInset` | 12 / 16 / 20 |
| Section card: a hairline between rows, from either side (with `Gutter` too) | step | 6 / 8 / 10 |
| Setting with no control: its name | centred in its row | |
| Tooltip: its line from the bubble's top and bottom; from its sides | `MenuInset`; step | 4 / 6 / 8; 6 / 8 / 10 |
| Popover, Flush card: rows' fill from the panel's edges, all four sides | `Sizes.MenuInset` | 4 / 6 / 8 |
| Card row (picked): text in its fill, so it lands on the card inset | `CardInset` − `MenuInset` across, a step down | 8 / 10 / 12 |
| Menu row: content in its fill | `ControlInset` across, centered down | |
| Icon in a square (action, toggle button) | centered both ways | |
| Boxless at rest (quiet button, action, toggle button, list row) on a content edge: ink on the edge, fills into the gutter | `Box.Bleed` (`ControlInsetSize()` for a button, a step for `ListRow.Bleed`) | |
| Items side by side | one centre line on their controls (a block: one top); a label over a control and a message under it hang off it and move no control; captions on one line, a step under the tallest | |

A boxed control's side is about 1.3 times its vertical room (a 13pt
line's ascent and descent are about 15.6pt). A checkbox, radio or switch has
no bezel to stand in from: its glyph starts at the content edge the text
above and below it starts at. A quiet button, an action or a toggle button
has a box that only shows on hover, press or on: where it starts or ends a
column of content, set `Box.Bleed` (`kit.Action.Bleed`,
`kit.ToggleButton.Bleed`, `kit.ListRow.Bleed`) so its ink lines up with the text around it while
its fills reach out past it, as Linear's and GitHub's do; between others in
a bar or a track (a segmented control) it keeps its inset. Leave the bleed's
room beside it. `layout.CardInsetSize()` and `CardRowInsetSize()` are the
card insets as widths. Its glyph is a token too: `Sizes.Check` (a
checkbox's or a radio's square, 14) and `Sizes.SwitchWidth` and
`SwitchHeight` (a switch's track, 28 × 16) at every density;
`layout.ToggleIndicator(sizes, kind)` reads them for a custom painter.

### Components (`flatui/kit`)

Design-system pieces as plain structs whose `Layout()` builds the tree
from roles and tokens only, so the theme restyles them: `PaneHeader`
(caption title, meta, trailing actions on the chrome bar), `Tabs` (active
tab on the content surface or `Surface`; tabs are told apart by their own
rounded shape and fill, a plain `TabGap` of the strip between them, no
hairline; tab node
IDs are `Tab.ID`; `AutoFill` picks natural or equal widths in the current
layout pass from host-measured tab content, including tab padding and close
actions, `Rest`, trailing nodes and `End`; the equal-width branch reports a
rect at `Tabs.ID + ".fill"`. `Fill` still forces equal widths. `Scroll` with an
`Offset` you keep scrolls a strip that does
not fit instead of squeezing it, `MinTabCols` the narrowest `Fill` tab (an `AutoFill` strip with no room for that scrolls its tabs at their names' width, at most `MaxTabCols`); `End`
nodes sit at the far end; `Rest` takes the room the tabs leave before them, decided in the same frame and never scrolled (a `layout.Fit` with a `MinWidth` there drops it when too narrow; a `Fill` strip has none); `kit.HoldTabs` and `Held` keep the next close button
under the pointer until a `LeaveEvent` for the strip; `InsertAt: &slot` draws a dropped tab's insertion line (an accent bar at `Tabs.ID + ".insert"`) before tab `slot`, or after the last at `len(Tabs)`; `KeepEnd: kit.NameEnd(name)`
on a tab or list row keeps a cut-off name's extension, "agentl….go", over
`layout.Label.KeepEnd`), `ListRow` (icon,
title, meta, trailing nodes; `Selected` + `Active` is the strong
selection, `Selected` alone the quiet one; `Indent` for trees; `Bleed` puts its content on the node's edges and its fills a step out past them, for rows in a column of content; `Runs` for
a rich title in `Title`'s place, a run with a zero `Style` taking the
title's; `Detail` a column after the title — a signature — that a
`Popover`'s rows line up past their widest title and cut before the
title, at `kit.DetailID(id)`; `DetailKeepEnd` keeps a cut-off detail's last bytes, cutting it in the middle — a path's last folder, "~/Projects/…/penne"; `Code` sets the title, its runs and the
detail in `TextCode`; `Group` captions a popover's run of rows; `Glyph` text in the icon's column and color when `Icon` is
`IconNone` (a calculator's `=`); `Leading`
nodes between the icon and the title — a search hit's line number in a
right-aligned gutter; `Tooltip` the row's — a cut-off path in full;
`Natural()` the row at its content's width, for a `layout.Fit`'s
`Measure` choosing between a row and a shorter one), `Icon` (a component's icon alone: 16pt in a window, its glyph in
a terminal), `Segmented`
(uses `layout.Fit` to show options side by side while they fit, then a button
with the selected value and a popup when narrow; toggle `Open` in app state
from a click on `ID`, `Highlighted` marks its keyboard choice, `Tooltip` applies
to the control, and option IDs stay `kit.OptionID(id, i)`; the options sit
on a lifted track (`FillLift`) and the chosen one is the selection:
filled with the accent (`FillAccent`) under strong on-accent text, inset
`kit.SegmentInset` points inside the track so a rim of track frames it, on
a page and on a card alike (a terminal paints its cells accent); the
control's focus ring lands on it), `ToggleButton` (an on/off
button with a short `Label` or an `Icon`: a control-sized square in a
window, bare while off and pressed in (`FillInset`) while `On`; flipping it on a click, Space or Enter is
the app's), `Badge` with a `Tone`, `Keys` (a command's shortcuts, each chord on its own keycap: a small rounded tile on the pressed wash, spaced apart in a terminal; `Disabled` greys them), `Chip` (a badge-shaped button, one line of text tall, optional leading icon, for actions inside a line of text; a neutral one is lifted like a button, a toned one on its tone's tint), `Section`, `Divider` (a titled line between a list's
groups),
`Setting` (name, description, control right-aligned in a fixed column, `ControlW` points, so every row's text ends at one edge; a row too narrow for it stacks by itself, `Stacked` forces that; `Modified` draws the name in the accent with `NameTip` as its tooltip, and `Reset` — a `kit.ResetAction(id, tooltip)`, a small round button, while the value is not its default — shows in a gutter at the row's end that is reserved by default (`NoReset` reclaims the space in forms without row resets), so a change moves nothing and every row's control ends at one edge; the words are the app's), `Section` (a caption over rows; `Card` sets them on a rounded `FillTint` group with hairline washes between them in a GUI, its rows a step in from the sides as a step sits above and below them; `Gutter` keeps the Settings' gutter inside the card's right margin, so the reset sits in the card beside its row's control, and `kit.WithGutter` gives another row (a tree) that column; `Flush` lets rows reach the card's sides for `CardRow`s — rows that are picked, whose rounded selection (`FillSelection` when `Active`, else `FillSelectionRaised`) stands the menu inset (`layout.MenuInsetSize()`) inside the card's sides and hairlines on all four sides, as a popover's rows do, their content set in it as a control's label is in its bezel: the control inset (`layout.ControlInsetSize()`) across and a step above and below), `EmptyState` and `Popover` (a raised overlay under `Anchor` — or beside it with `Beside`, on its right, its left when only that has room, or over it with `Over`, centered on it and level with its top, so a title bar's search field opens into its results as one surface, its `Field` row at the field's height — as tall as its content, `Width`
wide or, zero, as wide as its rows' titles in the host's font: from the
top a `Header` line — a mode switch, a status, actions, a cell apart —
an optional `Field` — a quick open's query, spanning the panel; an `Input` is drawn bare, a bar tall, its text in line with the rows' and a hairline under it, so the panel is the field, `FieldIcon` (a search glass) before it in the rows' icon column —
`Children` (edge to edge, past a hairline from a list under them; with
`Inset` each starts where the rows' text does, a step in from the sides
and a cell in a terminal, so prose and form rows need no padding of
their own — a `Scroll`'s content is inset rather than the `Scroll`, and a
`Rule` still spans the panel), then `Rows
[]kit.ListRow` (or `List`, a list the caller builds — a `flatui.Select`'s
rows — inset as rows are) as a menu: a step in from the
panel's edges in a window so the selection's rounded fill floats inside
it, details lined up, each `Group`'s caption over its rows; `Empty` for no
rows, `ListRows` to hold the list that many rows tall (the app scrolls and
passes the rows shown), a `Footer` — documentation, a hint — under a
hairline, and a `Preview` body under the list past its own hairline, edge
to edge: with all of them it is a Find in Files dialog. The app
passes content and state; the popover sets padding, fonts and colors).
A pane is a `PaneHeader` over a body Col with `PanePadding: true`; rows
and an `Inline` empty state inside it add no inset of their own.
A tree's row says its `Level` (1 at the top): a window draws a line down from
each folder above it and marks `LitLevel`'s, the way to the open file; `Mark`
and `Field` stand in the icon's and the title's place. `ShowWhole` (`layout.Label`'s)
shows a cut-off name whole, over its place, as soon as the pointer is on it.
Stateless: selection and values are app state, clicks are MouseEvents on
the IDs. Buttons stay `layout.Button` (`Default` primary, plain secondary,
`Plain` quiet).

```go
kit.ListRow{ID: "file:3", Icon: layout.IconFile, Title: name, Meta: dir,
	Selected: i == s.cursor, Active: s.focus == paneFiles}.Layout()

kit.Popover{ID: "complete", Anchor: "caret", Width: layout.Fixed(48),
	Rows: []kit.ListRow{{ID: "c:0", Title: "Println", Detail: "func(a ...any)", Code: true, Selected: true, Active: true}},
	Footer: doc}.Layout()
```

### Controls

Give controls IDs: clicks arrive as `MouseEvent`s targeting them, and keys
are the app's (Enter or Space on the focused control, a focus ring for Tab).
Controls hold no interaction state: `Checked`, `Value`, `Focused`, and
`Disabled` come from app state. In a window the host shows hover, press,
the pointer shape (a hand over controls, an I-beam over inputs), and
tooltips itself — no events, no app state. `cmd/flat-settings` uses every
control.

```go
layout.Toggle{NodeBase: layout.NodeBase{ID: "notify"}, Kind: layout.ToggleSwitch,
	Label: "Notifications", Checked: s.notify, Focused: s.focus.Focused(fNotify)}
...
case flatte.MouseEvent:
	if ev.Target == "notify" && ev.Action == flatte.MousePress {
		s.notify = !s.notify
	}
```

### Measured list paging

For a list, tree or table in a pane without keyboard focus, set `Unfocused` on a view copy before calling `Rows`. The selection stays accessible and uses the quieter selection fill.

For uniform-height rows from `flatui.List.Rows`, adopt each layout event:

```go
case flatte.LayoutEvent:
    s.items.Adopt(e, "items")
```

The list uses native `PointRects` before rounding in a window and `Rects`
in terminal cells. Initial layout can request one measurement row, then
settles the full page before painting. Positive viewports keep at least one
accessible row; zero-height viewports show none. Give the Col returned by
Rows a growing height and set its viewport ID explicitly to the same ID
passed to Rows. Existing `SetHeight` remains available when the app chooses its own page size.
`LayoutEvent.PointRects` is an independent handler-owned map in native
windows; terminals leave it nil, `LayoutEvent.Line` 0 and `Faces` nil. Native fractional geometry changes also
produce layout events, even if their rounded cell rectangles are unchanged.

### Inputs and the cursor

Put a field in the tree with `TextField.Layout(id, focused)`. With
`Frame.Root` set and `Frame.Cursor` nil, the runtime places the cursor at the
caret of the topmost focused `layout.Input` that is visible — no origin or
label-width arithmetic in `View`:

```go
layout.Row{NodeBase: layout.NodeBase{Gap: 1}, Children: []layout.Node{
	layout.Label{Text: "name:"},
	s.name.Layout("name", s.focus.Focused(0)),
}}
```

A focused Input scrolls horizontally to keep its caret visible.
`Frame.CursorStyle` styles that cursor (for example a steady bar for an
editor). A macOS window also shapes a `layout.Text`'s carets by it (bar,
underline, or a see-through block; `Color` colors them) and keeps every
caret steady unless it says `Blink` (nil: blinking bars). Set `Frame.Cursor` yourself when you need a cursor somewhere else;
it wins.
`cmd/flat-modal` shows the shape.

### Widgets in a layout tree

Several widgets expose `Layout() layout.Node`, so they slot straight into a
frame tree instead of being rendered and positioned by hand:

| Widget | `Layout()` produces |
|---|---|
| `flatui.TabBar` | A `Row` of tabs, each a `Row` of blank-in-a-window cap `Icon`s around a filled, padded `Label` on a `Round` box (the same cells in the terminal; spaced pills in a window), or one bordered `Text`; tags rects when `WithID` is set. `Handle(ev)`: ←/→ and Home/End while it has focus, ⇧⌘[ / ⇧⌘] and ⌃⇥ / ⌃⇧⇥ (wrapping; give it those app-wide), a left press on a tab. `flatui.Paginator.Handle(ev)` likewise: ←/→ and Page Up/Down a page, Home/End the ends. |
| `flatui.List` | `Handle(id, ev)` is a native list's whole behaviour, for the keys while it has focus and pointer events on it (after the app's own, Enter say): ↑/↓, Home/End and ⌘↑/⌘↓, Page Up/Down (a page of `Height`), a left press on a row selects it, the wheel over it scrolls (trackpad fractions add up), a letter jumps to the first row whose `Label(i)` starts with what was typed (set the `Label` func; letters within a second make a prefix, the same letter again steps through its rows, as on a Mac), and a press or drag on `Bar(id)` (a `layout.ScrollBar`, ID `id:bar`, laid out beside the rows) scrolls to it. `SetMultiple(true)` makes a selection set: ⌘-click toggles a row, ⇧-click and ⇧↑/↓ extend from the anchor, ⌘A selects all; `IsSelected(i)` and `Selection()` read it (`Rows` marks each). `ScrollTo(offset)` scrolls the window, keeping the cursor in it (for a scroll bar); `Scroll(rows)` moves the window alone, leaving the selection (for a wheel; the next move brings it back). `Rows(id, row)`: the visible rows as nodes — each wrapped in a `Row` with ID `id:index` (click `Target`) and `Box.Selected` on the selected one; the returned Col is the app's: give it an ID and `H: layout.Grow(1)` to size the list from its solved height. `Layout()`: a `Text` leaf of the visible rows via `RenderRow`. |
| `flatui.Table` | `Handle(id, ev)`: `List.Handle`'s keys and pointer for its rows, typing to select by the first column; `SetMultiple`, `Selection` and `Bar` as `List`'s. `HeaderLayout(style)` and `Cells(cells, style)`: Rows of column-width Labels one column apart (they line up in a window too), in a window a list row tall (`layout.RowSize()`) with a step in from either side, as a `kit.ListRow`'s content; `Rows(id, row)`: body rows like `List.Rows`. |
| `flatui.Tree` | `Handle(id, ev)` is a native outline's: ↑/↓, Home/End, ⌘↑/⌘↓, Page Up/Down, → opens a folder then enters it, ← closes it then goes to the parent, a letter jumps to the first row starting with what was typed (as `List`'s), a press selects, a double click toggles a folder, the wheel scrolls. `Rows(id, row)`: the visible rows like `List.Rows`, each ID'd `id:<node ID>` (stable as the tree expands). `Expand(ids...)` and `CollapseAll(keep...)` open and close many at once; `IndexOf(id)` is a row's place without a walk. `Scroll(rows)` moves the window for a wheel and leaves the cursor (moves reveal it again); folding keeps the cursor on its item. `SetSticky(true)` turns on sticky folders: `Pinned()` is the ancestors of the window's top rows that scrolled above it, outermost first, for the app to draw over the window's first rows (one row always stays the tree's), and moving the cursor keeps it below them (the wheel still scrolls past it). |
| `flatui.Viewport` | `Handle(id, ev)`: ↑/↓ a line, Page Up/Down a page, Home/End and ⌘↑/⌘↓ the ends, the wheel over `id`, a press or drag on `Bar(id)` (ID `id:bar`). A `layout.Scroll` over its lines at the current offset, as tall as the visible slice: a `Label` when plain (for `SetWrappedContent`, a wrapping `Label` of the raw text, so a window wraps it in its font), a `Text` when styled. Wrapped content breaks at words. Call `Adopt(rects, id)` with each `LayoutEvent` (id: the node holding `Layout()`) instead of `SetSize`: it sizes the viewport from that node and scrolls over the lines the host laid the text out in, so a window's scroll range, `AtBottom`, and `ScrollPercent` are its own; a viewport sent to the bottom stays there. |
| `flatui.Progress` | A `layout.Meter` of the bar's width and the percent label: the same text in the terminal, a native bar in a window. |
| `kit.Action` (`github.com/lunguini/flatte/flatui/kit`) | A compact icon action; `IconNone` draws `Glyph` as text in both hosts, and a window sizes it to that text (two cells in the terminal). |
| `flatui.TextField` | `Handle(id, ev, fx) bool` is the whole of a text input: give it the field's keys (while focused, after the app's own), pastes and clipboard answers, pointer events, and menu choices. It types, moves, selects, cuts, copies, pastes, undoes, and redoes with each platform's standard bindings — ←/→, ⌥/Ctrl word moves, ⌘←/→ and Home/End, ⇧/⌘/⌥ ↑/↓ to the start or end, Shift with any move to select, modified ⌫/⌦, ⌘A, Ctrl+A/E/U/K/W, Alt+B/F/D, and on a Mac ⌃F/B/D/H/T/Y (the full table is on `Handle`). Plain ↑/↓, Enter, Escape, and Tab are the app's; to give any other key a meaning, take it before calling Handle. Pointer: click, Shift+click, drag, double-click word (drag by words), triple-click all; a drag that leaves the field keeps selecting. Return `EditMenu()` from `App.ContextMenu` for its ID, and route an app's own Edit menu with `Do(flatui.EditCopy, fx)`. `Edit(key) bool` is the keys alone. What the app sets itself (`InsertText`, `Value`) is not the user's to undo. `Layout(id, focused)` shows the value, caret, and selection. |
| `flatui.Select` | `Handle(id, ev)` is the whole of a native pop-up button: give it its keys while focused or open and pointer events when `Captures(m)` (including drag and release after dismissal), before the app's own handling. Forward `LayoutEvent` while open for paging and scrolling sized to the solved menu viewport. `ClearSelection()` leaves `Selected() == -1` and `Value() == ""` until a choice is made. Closed: Space/Enter/↑/↓ open it on the choice, a letter chooses by name. Open: ↑/↓, Home/End, ⌘↑/⌘↓, Page Up/Down move, a letter highlights by name (a searchable one types into its query), Enter/Space choose, Esc closes, Tab closes and stays the app's; a press on an option (or a release on one after pressing the button) chooses, hover highlights, the wheel scrolls the list and keeps the highlight in view; a press anywhere else closes it and goes no further, the wheel elsewhere is taken; `FocusEvent{Focused: false}` closes it (a resize leaves it anchored under its button). A dropdown: `LayoutWithButton(layout.Button{NodeBase: layout.NodeBase{ID: id}, Focused: focused})` supplies normal button sizing/style/tooltip; an empty label uses the selected value and a `Chevron` (down, up while open). `Layout(id, focused)` is a `Button` showing the value and ▾ plus, while open, its options as an overlay anchored under it (rows `id:option:i`); `Click(target, id)` opens/closes or chooses; `Open`/`MoveUp`/`MoveDown`/`Confirm`/`Close` for keys. Option rows have GUI item padding, and the popup measures its labels in the active font. `SetInline(true)` makes it a segmented control or radio group (`LayoutSegmented(kit.Segmented{ID: id, Focused: …})`, a pop-up button only when too narrow; `LayoutRadios(id, focused, vertical)`): ←/↑ and →/↓ step the choice, Home/End the ends, a press on a segment or radio (`id:i`) chooses; the track and group are `id:track` and `id:group`. `SetDisabled(true)`: Handle uses nothing. |
| `flatui.Popup` | A popover's open state with a native dismissal: lay out `kit.Popover{ID: id + ":menu", Anchor: id}` while `IsOpen()`, give `Handle(id, ev)` the trigger's pointer events, every event while open, and trailing gesture events when `Captures(m)` is true. A press on `id` toggles it, Esc closes it, a press elsewhere closes it and goes no further (nor its release), the wheel elsewhere is taken, `FocusEvent{Focused: false}` closes it; events on the popover's own `id:…` nodes stay the app's. |
| `flatui.Toggle`, `flatui.Slider` | A checkbox's or switch's state (`Checked`, `Disabled`) and a slider's (`Value`, `Steps`, `Disabled`). `Toggle.Handle(id, ev)`: Space or a left press flips it; `Layout(id, kind, label, focused)` is the `layout.Toggle`. `Slider.Handle(id, ev)`: ←/↓ and →/↑ a stop (a twentieth when free), Page Up/Down a fifth, Home/End the ends, a press or a drag the value under the pointer (a terminal's drag followed off the slider to the release: give it every pointer event); `Layout(id, focused)` is the `layout.Slider`. Disabled, neither uses anything. |
| `flatui.TabStrip` | A `kit.Tabs` strip's state: `Active` and a tab being dragged. `SetTabs(tabs)` after each change to them; `Layout(kit.Tabs{ID: …, Tabs: tabs})` fills `Active` and, mid-drag, `InsertAt`. `Handle(ev) (TabChange, bool)`: ←/→ and Home/End with focus, ⇧⌘[ / ⇧⌘] and ⌃⇥ / ⌃⇧⇥ wrapping (app-wide), a left press shows a tab, a press on its `Close` action or a middle press on a closable tab reports `TabClose`, a drag reports `TabMove` (`Index` to `To`) on the release, Esc mid-drag puts it back. The app removes or moves its own tabs; `Active` already follows. |
| `flatui.FocusRing` | Which pane or control has focus. `Next`/`Prev`/`Select` are the keyboard's; `Point(i)` is a click's: `Ring(i)` is true only for keyboard focus, so a control shows its focus ring after Tab and not after a click, as on a Mac (a text input shows its caret either way). |
| `flatui.Textarea` | `Handle`, `Do`, `EditMenu`, and `HandleMouse` as `TextField`'s, by line, plus the rows: ↑/↓ with the goal column (the event's host caret when it has one), ⇧ to select, ⌘↑/↓ and Ctrl+Home/End to the document's ends, ⌥↑/↓ and Ctrl+↑/↓ by paragraph, Page Up/Down by the height `SetSize` gave, ↩/⇧↩ a line break, and on a Mac ⌃N/P/O too (table on `Handle`). ⌘↩, Ctrl+Enter, Tab, and Escape stay the app's; an app that wants ↑/↓ (history, completion) takes them before Handle. Double/triple-click drags extend by words/lines. `Layout(id, focused)` shows the value, cursor, selection, soft-wrap, and scroll — in the terminal the same cells as `ViewWithSelection`. Size it from the node's rect (`LayoutEvent`). |

### Accessibility

A window exposes every frame to VoiceOver from the layout tree, with no
app code for most of it. Roles come from the nodes: a `Button` is a
button (its `Label`, else its `Tooltip`, is what VoiceOver reads), a
`Toggle` a checkbox, switch or radio button, a `Slider` a slider, an
`Input` a text field (a text area when `Multiline`), a `Label` static
text, a `Text` that is `Focused` or has a caret or a selection a text area
(its visible text, caret line and selection),
a `Meter` a progress indicator, and a container with an `ID` and an
`Interactive` box a button. Kit components set their own roles: `ListRow`
is a row, `CardRow` a row, `Tabs` a tab group of tabs, `Segmented` a
group of radio buttons, a `Setting` a group named by its name, and a
`Section` with a `Title` a group named by it. A row, a tab or a button
reads the text inside it as its label; buttons inside it (a tab's close)
stay buttons of their own (`Close main.go`: `kit.Action.Label` names one
whose tooltip does not say which). A tree's rows (`flatui.Tree.Rows`, a
`ListRow` with a `Disclosure`) say their level and whether they are open
(`Access.Level`, `Expandable`, `Expanded`). Pressing an element (a button, a toggle, a
row, a tab or a menu item with an `ID`: `AccessRole.Pressable`) delivers
a press and release on that node at its middle, so the app sees an
ordinary `MouseEvent` targeting it even where a child covers the middle;
a list or a group offers no press of its own.

Say what a node is when its kind does not:

```go
layout.Row{NodeBase: layout.NodeBase{ID: "rail.files", Tooltip: "Explorer",
	Box: layout.Box{Interactive: true}}, Children: icon}            // a button named "Explorer"
layout.Col{NodeBase: layout.NodeBase{Access: layout.Access{Role: layout.AccessList, Label: "Problems"}}, Children: rows}
layout.Label{NodeBase: layout.NodeBase{Access: layout.Access{Label: "3 problems"}}, Text: "⚠ 3"}
layout.Col{NodeBase: layout.NodeBase{Access: layout.Access{Role: layout.AccessHidden}}, Children: decoration}
```

An editor drawn as a cell grid says it has the keyboard and what is
selected, in content cells (either end first, and past the lines shown
where the selection goes on); neither draws anything:

```go
layout.Text{String: lines, Focused: s.focused, Caret: caret,
	SelStart: layout.Caret{X: 4, Y: 0}, SelEnd: layout.Caret{X: 2, Y: 3}}
```

VoiceOver reads the grid as shown, line numbers in it included. It is not
yet told where on the screen a range of the text is, and cannot move the
caret or the selection itself.

An icon-only control needs a `Tooltip` (or `Access.Label`) to be named.
The tree is built only after an assistive app asks for it
(`layout.Metrics.Access`; `Scene.Access` holds it), so frames cost nothing
for it otherwise. Tests read it with `layout.LayoutScene` and
`Metrics{..., Access: true}`.

### Geometry-based hit-testing

With `Frame.Root`, route on the target ID directly:

```go
case flatte.MouseEvent:
	if ev.Action == flatte.MousePress && ev.Target == "sidebar" {
		s.focus = paneSidebar
	}
```

Native windows send `MouseMotion` when the pointer moves without a button.
They also send `ModifiersEvent` when held modifiers change, so an app can
update a hover while the pointer rests. Set `Frame.Pointer` to
`PointerShapeHand` for a native pointing hand, or `PointerShapeGrab` /
`PointerShapeGrabbing` for an open or closed hand while something can be or
is being dragged; a window applies it during button drags too. The default
keeps the host's control and text-field cursor behavior. Terminal hosts report modifiers on
mouse events, need `MouseModeAllMotion` for unpressed pointer movement, and
ignore `Frame.Pointer`.

`TargetRect` makes the click node-local without a rect lookup:

```go
if ev.Target == "list" {
	s.list.Select(s.list.Offset() + ev.Y - ev.TargetRect.Y)
}
```

Over an ID'd `layout.Input`, `MouseEvent.HasCaret` is set and `Caret` is the
byte offset into its value under the pointer, as the host laid the text out
(exact in cells, and in a window's proportional font) — pass it to
`Textarea.MoveTo` / `MoveToSelecting` for click and drag. In a window, a drag
that began on an Input keeps targeting it until release. While a multi-line
Input has focus, a window also sets `KeyEvent.HasCaret`/`Caret` on ↑/↓ to the
caret one of its visual rows away; terminals leave it unset (the widget's
rows are the terminal's):

```go
case flatte.KeyDown:
	if key.HasCaret {
		s.ta.MoveTo(key.Caret)
	} else {
		s.ta.MoveDown()
	}
```

`layout.ScrollBar.OffsetAt(y, height)` maps a press or drag on a bar to the
offset that centers its thumb there (`List.ScrollTo`, `Viewport.ScrollToLine`).

Over a `layout.Slider` with an ID, a window's left press sets `MouseEvent.HasValue`
and `Value` (0 to 1: where the knob would sit under the pointer, exact in
points and snapped to the stops), and keeps the drag on the slider until the
button is released, wherever the pointer goes, even outside the window; the
slider also grabs a press within a few points of it. Take `Value` whenever
`HasValue` is set. Escape during the drag ends it with a `Cancel` release whose
`Value` is the one before the press (the window consumes the Escape). A
terminal sets none of this: map the press with `Slider.ValueAt`.

```go
if ev.HasValue && ev.Target == "volume" {
	s.volume = ev.Value // press, drag, release and cancel
}
```

### Geometry in state

When widget state depends on solved geometry — a list whose visible row count
comes from its pane, a detail pane's width, a hosted app sized to a pane —
handle `flatte.LayoutEvent` the way you handle `ResizeEvent`:

```go
case flatte.LayoutEvent:
	s.rects = ev.Rects // keep it if other code needs geometry later
	s.list.SetHeight(ev.Rects["list"].H - 2)
```

With `Frame.Root`, the runtime solves the tree and, if the ID'd rects differ
from the ones it last delivered, delivers them **before painting**, then
renders again — up to two times per frame, which covers the usual chain
(pane size → list rows → row rects). The frame on screen therefore already
reflects adopted sizes. Geometry still changing after two passes is painted
as-is and re-delivered on the next render, so a non-converging app cannot
stall the loop. Effects queued while handling a `LayoutEvent` run right after
that frame.

A `LayoutEvent` arrives only when geometry **changes**. If your state starts
consuming geometry without it changing — for example switching between two
screens with identical layouts — adopt the rects from the last `LayoutEvent`
you kept; unchanged, they still describe the frame.

Without `Frame.Root` (string frames), solve at event time yourself. Because
`SolveAndCompose` records every ID'd node's rect, that path is a map lookup
too — no coordinate math in app code. For tabs:

```go
// Build once; WithID tags the strip and each tab with a layout ID.
s.tabs = flatui.NewTabBar(items...).WithID("header")

// Use one tree builder for event-time geometry and read-only rendering.
func (s *State) tree() layout.Node {
	return layout.Col{Children: []layout.Node{s.tabs.Layout(), body, footer}}
}

// In Handle, after ResizeEvent or any mutation that changes geometry:
s.rects = layout.Solve(s.tree(), s.width, s.height)

// In View: compose the same prepared tree without mutating state.
content, _ := layout.SolveAndCompose(s.tree(), s.width, s.height)

// In Handle: map a click to a tab index using the solved rects.
if idx, ok := s.tabs.HitTest(s.rects, m.X, m.Y); ok {
	s.tabs.SetActive(idx)
}
```

For app-defined regions (rows, dividers), give nodes IDs and look their rects
up directly, or feed rects into `flatui.ZoneMap` (`Clear`, then `Set(id, rect)`,
then `At(x, y)`). `ZoneScanner` remains as deprecated compatibility API.

## Menus

Declare menus beside `View`, derived from state; choices arrive as
`MenuEvent{ID, Target, Press}` (`Press`: the press that opened a context
menu, so a choice can act where it was asked for):

```go
app := flatte.App[State]{State: s, Handle: Handle, View: View, Menus: Menus, ContextMenu: ContextMenu}

func Menus(s *State) []flatte.Menu {
	return []flatte.Menu{{Title: "Edit", Items: []flatte.MenuItem{
		{ID: "cut", Label: "Cut", Disabled: !s.hasSelection,
			Keys: []flatte.KeyEvent{{Key: flatte.KeyCharacter, Rune: 'x', Mod: flatte.ModSuper},
				{Key: flatte.KeyCharacter, Rune: 'x', Mod: flatte.ModCtrl}}},
		{Separator: true},
		{ID: "wrap", Label: "Wrap Lines", Checked: s.wrap},
	}}}
}

func ContextMenu(s *State, target string) []flatte.MenuItem {
	if target != "editor" {
		return nil // no menu: the right-click is delivered as usual
	}
	return editItems(s)
}
```

- `Keys` are shortcuts: every host delivers a matching key as the item's
  `MenuEvent` instead of a `KeyEvent` (a disabled item's key does nothing).
  List a ⌘ chord for windows and a Ctrl chord for terminals. A terminal
  can send only a plain Ctrl+letter — no Shift, and not Ctrl+I/M/H/[ (Tab,
  Enter, Backspace, Esc). Avoid plain letters — they would be taken from
  text fields too. A window's menu also takes an ⌥ chord of a character
  (⌥Z), which would otherwise type one: it is taken from every field and
  terminal in the window. `MenuShortcut` finds
  an item by key.
- `App.ContextMenuAt(s, target, press)` is `ContextMenu` with the right
  press that opens the menu (`MouseEvent`: position, modifiers, `Caret` in an
  input), for menus that depend on where in the node the click landed; it
  wins when both are set. Every host passes it.
- A window shows `Menus` as its menu bar and `ContextMenu` as a native popup
  (right-click or Control-click). A terminal shows no bar; it draws the
  context menu over the frame at the pointer (↑/↓, Enter, →/← for submenus,
  Esc, mouse). An item with `Items` is a submenu; `Checked` shows a check.
- A Mac window's application menu is the standard one: About (name,
  version and icon from the bundle's Info.plist; outside a bundle the
  window title), Services, Hide, Hide Others, Show All and Quit. Put the
  app's settings command in any menu with `Role: flatte.MenuRoleSettings`:
  a Mac moves it to the application menu as Settings… (⌘, unless its
  `Keys` give a ⌘ chord), delivering its `MenuEvent` as usual; a terminal
  shows it where the app put it.
- `flatest.Driver` routes menus as `Run` does, so tests can send keys and
  right-clicks and assert the `MenuEvent`, and goldens show the popup.
  `cmd/flat-editor` has Edit and View menus and an edit context menu.

## Dialogs And Drops

Dialogs are effects whose answers fold into state, like `Go`:

```go
case cmdOpen:
	flatte.OpenFile(fx, "open", flatte.OpenDialog{Title: "Open", Types: []string{"txt", "md"}},
		func(s *State, paths []string, err error) {
			if len(paths) > 0 { // none: cancelled; err: ErrNoDialogs on a host without dialogs
				load(s, fx, paths[0]) // capture fx to chain the next effect
			}
		})
```

`SaveFile(fx, name, SaveDialog{Name: "untitled.txt"}, fold(s, path, err))`
answers "" when cancelled. `Alert(fx, name, AlertDialog{Title, Message,
Buttons}, fold(s, button))` answers the button index (the first is the
default; Esc picks a button labelled "Cancel"; -1 when dismissed).
`AlertDialog{Check: "Don't ask again"}` adds a checkbox under the message
(a window's is the system's suppression checkbox); `AlertChecked(fx, name,
d, fold(s, button, checked, err))` also answers whether it was ticked. A window
shows the system panels and alerts; a terminal draws them over the frame (a
path prompt with a directory listing and Tab completion; an alert with
buttons). In tests, `flatest.Driver.Dialog()` shows what the app asked for
and `d.Answer(flatte.DialogResult{Paths: ...})` / `{Button: i, Checked: true}` answers it.

A window delivers files or text dropped on it as `DropEvent{Paths, Text}`,
located (`X`, `Y`, `Target`, `TargetRect`) like a mouse event. A terminal
pastes a dropped file's path instead (`PasteEvent`).

On macOS, files the system asks the app to open (double-clicked in Finder,
dropped on the Dock icon, `open -a App file`) arrive as
`OpenFilesEvent{Paths}`, files and folders alike; the app bundle's
`Info.plist` declares the document types (`CFBundleDocumentTypes`). The
files a launch was asked to open come with Init's first events, so an app
can open them instead of restoring its last session. Terminal and browser
hosts never send it.

## Windows

Declare secondary windows from state, like menus; `View` draws each one:

```go
app := flatte.App[State]{..., View: View, Windows: Windows}

func Windows(s *State) []flatte.Window {
	if !s.showStats {
		return nil // not declared: closed
	}
	return []flatte.Window{{ID: "stats", Width: 30, Height: 7, Autosave: "my-app.stats"}}
}

func View(s *State, ctx flatte.RenderContext) flatte.Frame {
	if ctx.Window == "stats" {
		return statsView(s) // its Frame.Title titles the window
	}
	return mainView(s)
}
```

Document windows and tabs: declare every window from state — the main one
too, with ID `""` — and the app owns them all. One state and one loop serve
every window; `RenderContext.Window` says which one `View` draws.

```go
func Windows(s *State) []flatte.Window {
	var out []flatte.Window
	for _, d := range s.docs { // d.id "" is the main window
		out = append(out, flatte.Window{ID: d.id, TabGroup: "docs",
			TabWith: d.openedFrom, File: d.path, Edited: d.dirty()})
	}
	return out
}
```

| Field / event | macOS window | Terminal, browser |
|---|---|---|
| `Window{ID: ""}` declared | The app owns the main window: its close button is a `WindowCloseRequest`; undeclared, it hides and Run goes on with no window until `fx.Quit` | Ignored (the main window is the screen or page) |
| `TabGroup` | Windows sharing it tab together (the system's tab preference, Window ▸ Merge All Windows, ⌘\`, dragging a tab out); their tab bar shows a "+" | Ignored |
| `TabWith` | Opening, the window becomes the next tab of that open window | Ignored |
| no `TabGroup` | Never a tab, also where the system prefers tabs (an app that draws its own) | Ignored |
| `HideTitleBar` | Opens with the main window's title bar (`Options.HideTitleBar`, `TitleBarHeight`), for the same app-drawn header in every window | Ignored |
| `File`, `Edited` | The title bar's proxy icon and the close button's unsaved dot, kept current | Ignored |
| `WindowEvent{Kind: WindowNewTab, Window}` | The tab bar's "+" in `Window`: declare one with `TabWith: Window` | Never sent |
| `fx.FocusWindow(id)` | Brings a declared window to the front with the keyboard, out of the Dock too; a `WindowFocused` follows | Ignored |
| `RenderContext.FullScreen` | The window fills the screen and shows no buttons: a header beside them starts at the edge | False |
| `Menu{Title: "Window"}` | Joins the system's Window menu, under its commands | A menu like the others |
| `WindowEvent{Kind: WindowReopen}` | The Dock icon clicked with no window showing: an app that declares its main window opens one; otherwise the main window shows again by itself | Never sent |
| `OpenFilesEvent` | Files from Finder or the Dock: the app picks the window (the focused one, from `WindowFocused`) | Never sent |
| `QuitRequest` (`WithQuitRequests`) | ⌘Q: ask about every edited window, then `fx.Quit()` | Ctrl+C |

Menu commands arrive untagged, like keys: act on the window the last
`WindowFocused` named. Each window's own state can keep its own async work:
make `flatte.Sub(fx, func(s *State) *Doc { return s.docs[id] })` when the
window opens and keep it with the window; its folds are dropped once the
window is gone (see Async And Effects). `cmd/flat-windows` is a working example (`-gui`).

## System media controls

On macOS, opt in to Now Playing metadata and remote playback commands with
`App.NowPlaying`. Return nil when no item is active; the window clears its
metadata and disables its commands. `MediaEvent` arrives in `Handle`, where
the app performs play, pause, toggle, next, or previous. `CanNext` and
`CanPrevious` control whether the corresponding commands are enabled. This
feature does not change terminal input or require a window option.

```go
app := flatte.App[State]{
    State: s,
    Handle: Handle,
    View: View,
    NowPlaying: func(s *State) *flatte.NowPlaying {
        if s.track == nil {
            return nil
        }
        return &flatte.NowPlaying{
            Title: s.track.Title, Artist: s.track.Artist, Album: s.track.Album,
            Duration: s.track.Duration, Position: s.position, Playing: s.playing,
            CanNext: s.canNext, CanPrevious: s.canPrevious,
        }
    },
}

func Handle(s *State, event flatte.Event, fx flatte.Effects[State]) {
    if event, ok := event.(flatte.MediaEvent); ok {
        switch event.Command {
        case flatte.MediaPlay:
            // Resume through the app's player only if paused.
        case flatte.MediaPause:
            // Pause through the app's player only if playing.
        case flatte.MediaTogglePlayPause:
            // Toggle through the app's normal playback action.
        case flatte.MediaNext:
            // Skip only when the app has a next item.
        case flatte.MediaPrevious:
            // Skip only when the app has a previous item.
        }
    }
}
```

- `WindowEvent{Window, Kind}`: `WindowFocused` says which window ("" the
  main one) now gets keys and pastes — keys are not tagged, so track it and
  route keys yourself; `WindowCloseRequest` is the close button (a tab's
  too): stop declaring the window to close it (or keep it to ask first);
  `WindowNewTab` and `WindowReopen` are above.
- `MouseEvent`, `DropEvent`, and `LayoutEvent` carry `Window`; secondary
  windows get no `ResizeEvent` (their rects arrive as `LayoutEvent`s).
- A desktop window opens real windows (`MinWidth`/`MinHeight`, `Autosave`
  restores position and size; the Window menu has Minimize, Zoom, Full
  Screen); `window.Options` has the same fields for the main window. A
  terminal draws them as boxes over the main frame — `[×]` asks to close,
  a click focuses. `flatest.Driver.WindowFrame(id)` is a window's frame.

## GUI Window and Browser Canvas

The `window` module (`github.com/lunguini/flatte/window`) runs the same `App[S]`
in a macOS desktop window or a browser canvas (`js/wasm`, no cgo). Pass
`window.Options` to the single Run entry point; on other native platforms it
installs no host and Run falls back to the terminal:

```go
err := flatte.Run(ctx, app, window.Options{Title: "My App", Width: 80, Height: 24})
```

`window.Supported()` reports whether this build supports the GUI host: macOS
and js/wasm. A selected native window must be started from the main goroutine.
The GUI draws `Label`s in the theme's font by role, `Box` borders as rounded strokes
(an overlay's box as a raised surface edged by a faint hairline, its shadow
the elevation; a `Title` in the stroke), `Input`s as text fields — filled
with the theme's tint and no outline, a focus stroke and soft halo when
focused (`theme.ControlsOutlined`: outlined) — with input-method support (multi-line ones as text
areas), and `ScrollBar`s as thin thumbs; ANSI `Text`, `Chrome`, and string frames show as
a monospace cell grid with line-drawing, block, and Powerline characters
drawn as shapes (underlines keep their SGR style, curly, double, dotted or
dashed, and their `58` colour), so every app runs. Layout runs in points — `Fixed` sizes
are columns and lines (a line is the UI font's height plus line spacing),
`Pad`/`Gap` are 8pt steps, and a border takes a 12pt band with its stroke
down the middle, as a terminal border takes a cell — while `ResizeEvent`, `LayoutEvent`, and `MouseEvent` stay in
cells (`X - TargetRect.X` is exact inside the target). Ctrl-C goes to
`Handle`; quit with ⌘Q or by closing the window. ⌘←/⌘→ arrive as
`KeyHome`/`KeyEnd` (Shift kept), ⌘V as a `PasteEvent`, and other ⌘ chords
the menu does not own (⌘Q, ⌘W) as keys with `flatte.ModSuper` — copy, cut,
and select-all bindings are the app's. Fields' carets blink and stay inside
their fields. `window.Snapshot` renders the first frame to an image for visual
tests on macOS; browser calls return `window.ErrUnsupported`. Backend authors
draw the ops of `layout.LayoutScene`; point hosts can set `Metrics.RunRects`
to record rich-text hit fragments from their own font layout (nil uses
cell-sized geometry).

`Options.Theme` sets the look: colors for what the app leaves uncolored
(`Background`, `Surface`, `Text`, `Subtle`, `Title`, `Border`, `Field`,
`Accent` for focus, carets, and meters, `Selection`, `Track`), `Font` and
`MonoFont` families, `FontSize`, `TitleSize`, `MonoSize` (the cell grids'
code size, apart from the interface text: columns and lines are measured in
it; zero follows `FontSize`, and a design's `Type.Code.Size` sets it),
`LineSpacing`, `TerminalFont`, `TerminalSize` and `TerminalLine` (the
terminal face's; zero follows the code grid, and a design's `TerminalFont`
and `Type.Terminal` set them), `Radius`
(negative: square corners), and `ANSI`, the 16-color palette cell grids draw
ANSI colors 0–15 in, as a terminal profile does (`Dark` and `Light` carry
palettes tuned to read on their fields; colors 16–255 and true colors draw as
given). Start from `window.Dark()` or `window.Light()`
and change fields; zero fields keep the base's value. Nil follows the
system's light/dark appearance live; `Snapshot` draws `Dark` when nil.
`Options.Fonts` are registered before the first frame (CoreText on macOS,
`FontFace` in the browser). `window.FontFamilies()` lists the installed
families (`[]window.FontFamily{Name, Monospace}`, sorted by name ignoring
case) for a font setting to pick from; it is slow enough to call off the loop
in a `flatte.Go` and keep, and empty off macOS and in a browser. On a page the canvas fills `[data-flatte]`, and
page dimensions and device pixel ratio set its layout and backing resolution.
`Desktop`, `Width`, `Height`, `MinWidth`, `MinHeight`, `Autosave`,
`HideTitleBar`, and `Translucent` are ignored in a page; `Title` supplies the
fallback document title.

```go
th := window.Light()
th.Accent = color.RGBA{0x2e, 0x7d, 0x32, 0xff}
err := flatte.Run(ctx, app, window.Options{Theme: &th})
```

## Async And Effects

Application code should use the helpers below. The deprecated raw-channel
`Async` bridge was removed in the 2026-08 breaking stabilization increment;
use `Go` or off-loop `Effects.Send`. For direct callback-level tests,
`flatest.NewHarnessEffects` and `flatest.NewHarnessEffectsQueue` construct
test Effects; prefer `flatest.Start` when testing a complete app. A zero
`Effects` value has no update transport, so async helpers do not start work.

| If you need... | Use... | Notes |
|---|---|---|
| One async request | `flatte.Go(fx, name, work, fold)` | Work runs off-loop; fold mutates state on-loop. |
| Custom state update | `fx.Send(update)` | Off-loop escape hatch; may block for backpressure and returns false when cancelled or not configured. Handle/View/folds must not call it. |
| Periodic ticks | `flatte.Every(fx, name, interval, fold)` | Returns `ErrInvalidInterval` for a non-positive interval. App owns pause/reset policy. Runs for the loop's lifetime — if it must stop before quit, use `ScopeEvery` instead. |
| Long-running source | `flatte.Stream(fx, name, source, fold)` | Source receives `context.Context` and `send(value)`. Same lifetime caveat as `Every`. |
| Latest request wins | `flatte.Latest(fx, name, work, fold)` | Cancels and drops stale results by name. |
| Cancel latest request | `flatte.Cancel(fx, name)` | Only cancels work started with `Latest`. It does **not** stop `Every`/`Stream`/`Go` — for those, use a `Scope`. |
| Work for one part of the state (a window) | `w.fx = flatte.Sub(fx, func(s *App) *Window { return s.windows[id] })`, made once when the part is | An `Effects[Window]` for every helper above: folds apply to the part, and are dropped when `at` returns nil (the window closed), which also cancels the Sub's work. Its own `Latest` names (two windows' `"lint"` never supersede each other) and context; `w.fx.Stop()` cancels its work at once when the part goes. Update names are unchanged for the Tracer; host services are `fx`'s. |
| Cancellable group of work | `flatte.NewScope(fx, name)` + `flatte.ScopeGo`/`ScopeStream`/`ScopeEvery` | `ScopeEvery` returns `ErrInvalidInterval` for a non-positive interval. `scope.Cancel()` stops everything started through the scope (e.g. pause/restart a game tick — `cmd/flat-game`). Create a fresh scope to start again. |
| Persist state across runs | `flatte.SaveState(path, s)` / `flatte.LoadStateWithError(path, defaultState)` | Gob-encoded snapshot. Refuse or explicitly quarantine corrupt state before saving; the flagship samples preserve unreadable files. Unix syncs the containing directory after rename, while other platforms provide file sync + rename without portable directory fsync. |
| Print above inline frame | `fx.Print(...)` / `fx.Printf(...)` | Requires `flatte.WithInline()`. |
| Shell out to editor/tool | `flatte.Exec(fx, name, cmd, fold)` | Releases terminal, runs command, restores. |
| File picker | `flatte.SelectFile(fx, name, cmd, fold)` | App chooses command; `cmd/flat-file-select` shows platform picker selection. |
| Clipboard write/read | `fx.SetClipboard`, `fx.ReadClipboard`, `flatte.ClipboardEvent` | Reads are best-effort; unsupported terminals may never answer. A window uses the system pasteboard; custom hosts install clipboard callbacks with `Session.UseHostServices`. Pastes arrive as `PasteEvent` (⌘V in a window). |
| Notifications | `fx.Notify(flatte.Notification{Title, Body})` | Fire and forget, no answer. A window posts a system notification; a terminal emits OSC 9 (iTerm2, Ghostty, WezTerm), OSC 99 (kitty) or OSC 777 (foot, rxvt), wrapped for tmux (needs `allow-passthrough`); others ignore it. The framework never decides when: track `FocusEvent` (`WithReportFocus` in a terminal; a window always sends it when the app comes to or leaves the front) to notify only while away. flatest records them: `d.Notifications()`. |
| Alert sound | `fx.Beep()` | Fire and forget. A macOS window plays the system alert sound; a terminal rings its bell (BEL); pages ignore it. flatest counts them: `d.Beeps()`. |
| Suspend | `fx.Suspend()` | Releases and restores terminal state; Unix sends job-control suspend when supported. Apps should not assume a process stop on platforms without job control. |

## Navigation Recipes

### Multiple Pages

Use a screen enum:

```go
type screen int

const (
	screenHome screen = iota
	screenDetails
)

type State struct {
	screen screen
}
```

Switch in `Handle` and `View`. Mutate `s.screen` to navigate. See
`cmd/flat-pages`.

### Multiple Sections On One Page

Use `flatui.FocusRing`:

```go
type State struct {
	focus flatui.FocusRing
}

func NewState() *State {
	s := &State{}
	s.focus.SetCount(3)
	return s
}
```

Bind Tab/Shift-Tab to `Next`/`Prev`, then branch input by `Focused(i)`. See
`cmd/flat-workspace`.

### Scrollable Page Body

For a body of text, use `flatui.Viewport`; size it from `ResizeEvent` (or,
in a `Frame.Root` tree, with `Adopt` on `LayoutEvent`), not from `View`:

```go
case ev := ev.(type) {
case flatte.ResizeEvent:
	s.viewport.SetSize(ev.Width, ev.Height)
}
```

`View` should only render the current state. For a layout tree taller than the
window, use `layout.Scroll` (see [Scrolling](#scrolling)).

## Testing Recipes

| Need | Use |
|---|---|
| Test key behavior | Call `Handle` directly and assert fields |
| Test async folds | `flatest.Driver` with `Settle()` |
| Test timers | `flatest.Driver.Advance(duration)` |
| Test frames | `flatest.AssertGoldenFrame` |
| Test frame sequences | `flatest.AssertFrames` |
| Strip ANSI for assertions | `flatest.CleanFrame` |
| Record/replay an event script | `flatest.Recorder` + `flatest.Replay` |
| Keep window tests off the desktop | Automatic under `go test`; `windowtest.Main(m)` in `TestMain` fails a run that shows itself |

Under `go test` the macOS window host is quiet: the app never activates or
takes a Dock icon, its windows are made and ordered but fully transparent,
click-through and never key, and it installs no menu bar, status item or
global shortcut, sets no cursor, plays no sound, posts no notification, shows
no dialog (answered as dismissed), and copies to a private pasteboard instead
of the user's clipboard. Drawing and `Snapshot` pixels are unchanged.
`FLAT_TEST_ONSCREEN=1 go test ...` shows the windows to watch a test.
`window/windowtest.Main` (in `TestMain`: `os.Exit(windowtest.Main(m))`) fails
the run if a test still showed a window, activated the app, installed a menu
bar or changed the general pasteboard; with `FLAT_TEST_ONSCREEN=1` it only
reports. It cannot see windows inside a sandbox that hides the window server's
list, and says so under `-v`.

`flatest.Driver` is a deterministic logic harness, not a terminal emulator.
It drains queued updates synchronously to completion, whereas `Run` drains a
bounded snapshot per paint; compare converged state and frames, not redraw
cadence. `Driver.Frame` uses a fixed width and a zero-value color profile, and
does not model the renderer, terminal input/signals, or capability actions such
as suspend, exec, clipboard, and inline scrollback. `Recorder` stores event and
update names, not update payloads or `Settle`/`Advance` cadence; use `Driver`
directly for supersession and timing scenarios. Its update queue is intentionally
unbounded for deterministic convergence, so a malicious or erroneous
synchronous source can allocate memory proportional to its emissions.

Widget width/height setters clamp to 0..65,536 cells. This ceiling is far above
real terminal dimensions and prevents malformed public values from reaching
unbounded allocation or repetition primitives.

## Rules Of Thumb

- Do not add messages. Use events from Flatte and mutate app state directly.
- Do not hide key policy in widgets. Apps decide what keys mean.
- Do not start goroutines inside widgets. Use `flatte.Go`, `Every`, `Stream`,
  or `Latest` from app code.
- Use `Viewport` for too-tall content. The runtime does not turn arbitrary
  frames into scrollable regions.
- Use terminal delegation for tools the terminal ecosystem already solves well:
  editors, file pickers, pagers, and external workflows.


### Default item hover and native field pointer editing

`flatui.List.Rows`, `Table.Rows`, `Tree.Rows`, and Select options provide
interactive GUI rows by default. Named boxes can opt in with
`Box{Interactive: true}`. The host supplies a theme-aware hover fill and
pointing-hand cursor, respecting clipping and overlays. Explicit `Box.Hover`
overrides the default; `color.Transparent` disables the fill. Plain panels
and labels are unchanged. A named box with `Box{Resize: layout.ResizeColumns}`
(or `ResizeRows`) is a splitter: a window shows a resize pointer over it
(↔ or ↕); it draws nothing, and the app moves the border on `MouseMotion`.
A window grabs a splitter 3pt past each side of its box, so a 1pt hairline
splitter needs no padding around it. Menu surfaces opt out of extra panel padding; their border band supplies
the outer gap while option content keeps its item insets.

`Box.Edge` (`layout.SideTop`, `SideBottom`, `SideLeft`, `SideRight`) draws a
band of the theme's accent along one side in a window — an active tab's
top, a current row's marker; `Box.EdgeFill` draws it in another role
instead (`FillBorder` for the active tab of a pane without focus;
`kit.Tabs.Unfocused` does this). `kit.Tabs.Ground` gives each tab its own
fill on an unfilled strip, a plain gap between them (`Tabs.Gap`); the
background tabs get the `FillInactive` wash over it. Tabs and list rows keep their weight on selection. Use `kit.ListRow.Strong` for explicit emphasis.
`kit.PaneHeader.Bare` leaves a header on its pane's own surface,
and `Box.Tight` gives a `Round` box the control radius tabs have, `Box.Pill` fully round ends (a circle when square: a small round button), and `Box.InsetRight` stops a box's drawing short of its right side (a card with a gutter beside it), `Box.InsetX` draws it inside both sides (an option's fill inside a track), `Box.Focused` rings it as a focused control is ringed — one ring around a control made of several nodes (a `kit.Segmented`'s track), the controls inside drawing none of their own in a GUI. Terminals draw nothing for it, so mark the
node another way there as well (bold, a glyph). `Box.Flat` squares the two
corners along one side of a `Round` box (`Flat: layout.SideBottom` rounds
only the top, for a tab or a tab bar standing on the panel below); its
hover wash and `Edge` follow the shape. In a window, buttons,
fields and toggles follow the theme's control recipe: medium radius,
hover and press washes, a focus ring in the Focus color.

For single-line fields, apply pointer edits on the app loop:

```go
field := s.query.Layout("query", focused)
field.Clearable = true
// In Handle:
case flatte.MouseEvent:
    if s.query.HandleMouse("query", e) {
        // Apply the app's normal change handling if Value changed.
    }
```

Native `MouseEvent.Clicks` carries the OS click count: double-click selects
a word, triple-click selects all; normal/Shift click and drag preserve
selection semantics. `Input.Clearable` displays a trailing clear action
while nonempty and large enough. A press reports `MouseEvent.Clear` with
the same input Target; HandleMouse clears Value/selection on the loop.
Focus and any search/save side effects remain app policy. Bare fields are
supported; terminal rendering remains keyboard-editable and unchanged.

`Input.Trailing` puts controls inside a one-line field at its trailing
edge, as a search field's options: `kit.ToggleButton`s, or a `kit.Action`
on the value. They sit in a row inside the field's outline, at their own
widths; the text stops before them, and clicks on them are theirs (their
own IDs), not the field's. A terminal draws them at the field's end.

```go
q := s.query.Layout("query", focused)
q.Trailing = []layout.Node{
	kit.ToggleButton{ID: "case", Label: "Aa", Tooltip: "Match case", On: s.matchCase}.Layout(),
}
```


For macOS menu-bar utilities, pass `Desktop: &flatte.Desktop{...}` in
`window.Options`. It reuses the native `Frame.Root` renderer and `App.Menus`;
selected text arrives as `DesktopEvent`, and `fx.Desktop` controls showing,
hiding, capture permission and the global shortcut. See
[window/desktop.md](window/desktop.md) for bundle declarations and verification.

Terminal applications can opt into native media controls with
`flatte.Run(ctx, app, media.Controls{}, terminalOptions...)`. It uses
`App.NowPlaying` and `MediaEvent` without opening a window. On macOS call it
from the main goroutine; on other platforms the option is ignored. Passing
`media.Controls{}` with `window.Options` is also allowed; the window host
connects media when `App.NowPlaying` is set. A custom host checks
`Session.UsesNowPlaying()`, reads the current item from `Session.State()`,
and installs `HostServices.PublishMedia`; publishing runs on the state loop
and must return promptly.
