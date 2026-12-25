// Package layout is a flexbox-style layout and composition engine for Flatte.
//
// Every visual thing is a Node — an interface with two methods:
//
//	type Node interface {
//	    Size() (w, h Size)      // constraints for the parent's distribution
//	    Render(r Rect) string   // output at the solved rect
//	}
//
// Concrete types embed NodeBase for shared geometry (W, H, Pad, Gap, Bordered)
// and add their own fields. Row distributes horizontally, Col vertically.
// Text carries a string. Widgets may expose Layout nodes; the primitive nodes
// implement both methods.
//
// Solve returns geometry without painting. SolveAndCompose performs one shared
// top-down walk that distributes rectangles, records IDs, and paints leaves
// into a clipped cell buffer. Row and Col use that same compositor when they
// are rendered as nested nodes, so layout geometry and pixels cannot drift.
package layout

import (
	"image"
	"image/color"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lunguini/flatte/theme"
)

// --- Geometry types ---

type Rect struct{ X, Y, W, H int }

const maxInt = int(^uint(0) >> 1)

// saturating arithmetic keeps malformed, caller-authored geometry inside the
// representable int domain. Layout dimensions are counts, so negative widths
// and heights are treated as zero at the boundary.
func satAdd(a, b int) int {
	if b > 0 && a > maxInt-b {
		return maxInt
	}
	if b < 0 && a < -maxInt-1-b {
		return -maxInt - 1
	}
	return a + b
}

func satSub(a, b int) int {
	if b > 0 && a < -maxInt-1+b {
		return -maxInt - 1
	}
	if b < 0 && a > maxInt+b {
		return maxInt
	}
	return a - b
}

func nonNegative(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

func (r Rect) Inset(n int) Rect {
	return r.insetBy(sides{top: n, right: n, bottom: n, left: n})
}

// insetBy shrinks r by a per-side inset.
func (r Rect) insetBy(s sides) Rect {
	return Rect(insetOf[int](cells{}, rect[int](r), sidesOf[int](s)))
}

func (r Rect) Contains(x, y int) bool { return containsOf[int](cells{}, rect[int](r), x, y) }

// Intersect returns the overlapping region of r and s. If they do not overlap,
// it returns a zero-area rect anchored at the clamped corner. It is used to
// clamp a child's solved rect to its parent's inner box, so distribution
// overflow (e.g. two Fixed(8) children in a 10-wide row) can never yield a rect
// that escapes the parent or the frame — hit-testing trusts these rects.
func (r Rect) Intersect(s Rect) Rect {
	return Rect(intersectOf[int](cells{}, rect[int](r), rect[int](s)))
}

type SizeKind int

const (
	// SizeAuto is the default "no explicit claim" input. If a node can measure
	// natural content on an auto axis, its Size method should return
	// SizeContent. If it cannot, auto contributes zero on the parent's main
	// axis and stretches on the cross axis.
	SizeAuto SizeKind = iota

	// SizeFixed is an exact caller-specified cell count.
	SizeFixed

	// SizeGrow takes a weighted share of the parent's remaining main-axis
	// space after fixed/content children are allocated.
	SizeGrow

	// SizeContent is a measured natural size, not usually a caller-authored
	// mode. Text and containers return it when an auto axis can be measured
	// from content or children. It behaves like fixed on the parent's main
	// axis, while still stretching on the cross axis.
	SizeContent

	// SizePoints is an exact length in points, for layouts designed for a
	// window. A GUI lays it out exactly; a terminal reads it at a nominal
	// cell of PointsPerColumn × PointsPerLine, rounding up. Otherwise it
	// behaves like SizeFixed.
	SizePoints

	// SizeToken is a design-system length (Value is a Token): a GUI reads
	// it in points from its Metrics.Sizes, so density restyles it (and a
	// window's larger text grows the heights that hold it, theme.Sizes.Fit); a
	// terminal reads a height as one line and a width as the token's
	// regular points in columns. Otherwise it behaves like SizeFixed.
	SizeToken

	// SizeSteps is a length in layout steps (Value steps), as Pad and Gap
	// are: a GUI reads it at its Metrics.Step on either axis, so density
	// restyles it; a terminal reads a step as a cell. Otherwise it behaves
	// like SizeFixed.
	SizeSteps
)

// Token names a design-system length (theme.Sizes) for SizeToken.
type Token int

const (
	TokenRow          Token = iota + 1 // list, tree and tab rows (26pt regular)
	TokenControl                       // buttons, fields, segmented controls (34)
	TokenBar                           // pane headers, toolbars (42)
	TokenHeader                        // the window header strip (48)
	TokenIcon                          // an icon's width in rows, tabs and buttons (16)
	TokenMenuRow                       // popover and menu rows (30)
	TokenMenuInset                     // a popover list's inset from its edges (6)
	TokenControlInset                  // a control's label inset from its sides (12)
	TokenCheck                         // a checkbox's or a radio's square (14)
	TokenSwitchWidth                   // a switch's track width (28)
	TokenSwitchHeight                  // a switch's track height (16)
	TokenCardInset                     // a card's content inset from its edges (16)
	TokenCardRowInset                  // a picked card row's content inset in its fill: CardInset − MenuInset (10)
	TokenTab                           // tab strips (36)
	TokenTextLine                      // one line of the interface text (19)
	tokenEnd
)

// RowSize, ControlSize, BarSize, TabSize and HeaderSize are the design system's
// heights as Sizes (SizeToken); IconSize is an icon's width.
func RowSize() Size     { return Size{Kind: SizeToken, Value: int(TokenRow)} }
func ControlSize() Size { return Size{Kind: SizeToken, Value: int(TokenControl)} }
func BarSize() Size     { return Size{Kind: SizeToken, Value: int(TokenBar)} }
func TabSize() Size     { return Size{Kind: SizeToken, Value: int(TokenTab)} }
func HeaderSize() Size  { return Size{Kind: SizeToken, Value: int(TokenHeader)} }
func IconSize() Size    { return Size{Kind: SizeToken, Value: int(TokenIcon)} }

// TextLineSize is one line of the interface text tall (theme.Sizes.Line),
// a line in a terminal: what sits in a line of text (a kit.Chip). Fixed(1)
// is a line of the code grid, whose size is set apart from the text's.
func TextLineSize() Size { return Size{Kind: SizeToken, Value: int(TokenTextLine)} }

// MenuRowSize is a popover's or menu's row height (theme.Sizes.MenuRow), a
// line in a terminal.
func MenuRowSize() Size { return Size{Kind: SizeToken, Value: int(TokenMenuRow)} }

// MenuInsetSize is how far a popover's list stands in from its edges
// (theme.Sizes.MenuInset), nothing in a terminal, whose rows keep to
// the border.
func MenuInsetSize() Size { return Size{Kind: SizeToken, Value: int(TokenMenuInset)}.Cells(0) }

// ControlInsetSize is how far a control's label stands in from its sides
// (theme.Sizes.ControlInset), a column in a terminal: the side room of
// anything that should sit as a control does around its text, such as a
// card row's content inside its fill.
func ControlInsetSize() Size {
	return Size{Kind: SizeToken, Value: int(TokenControlInset)}.Cells(1)
}

// CardInsetSize is how far a card's content stands in from its edges
// (theme.Sizes.CardInset) on every side, two columns in a terminal (take
// .Cells(1) for a line down).
func CardInsetSize() Size { return Size{Kind: SizeToken, Value: int(TokenCardInset)}.Cells(2) }

// CardRowInsetSize is a picked card row's content inset inside its fill:
// the card inset less the menu inset the fill stands in, so the row's text
// lands where a plain card's does. A column in a terminal.
func CardRowInsetSize() Size { return Size{Kind: SizeToken, Value: int(TokenCardRowInset)}.Cells(1) }

// of is t's length in s (0: none).
func (t Token) of(s theme.Sizes) float64 {
	switch t {
	case TokenRow:
		return s.Row
	case TokenControl:
		return s.Control
	case TokenBar:
		return s.Bar
	case TokenTab:
		return s.Tab
	case TokenHeader:
		return s.Header
	case TokenIcon:
		return s.Icon
	case TokenMenuRow:
		return s.MenuRow
	case TokenMenuInset:
		return s.MenuInset
	case TokenControlInset:
		return s.ControlInset
	case TokenCheck:
		return s.Check
	case TokenSwitchWidth:
		return s.SwitchWidth
	case TokenSwitchHeight:
		return s.SwitchHeight
	case TokenCardInset:
		return s.CardInset
	case TokenTextLine:
		return s.Line
	case TokenCardRowInset:
		return max(s.CardInset-s.MenuInset, 0)
	}
	return 0
}

// regularSizes are the design system's regular-density lengths.
var regularSizes = theme.Default().Size

// regularPoints is t's regular-density length, the fallback for a backend
// without Sizes and a terminal's width reading.
func (t Token) regularPoints() float64 { return t.of(regularSizes) }

// PointsPerColumn and PointsPerLine are the nominal terminal cell a
// terminal reads Points sizes at: the 13pt macOS monospace cell, rounded.
const (
	PointsPerColumn = 8
	PointsPerLine   = 16
)

// Size is a one-axis layout constraint. Callers normally set Auto, Fixed, or
// Grow through the constructors below. SizeContent is produced by Size methods
// after measuring natural content, preserving the distinction between "caller
// forced this size" (Fixed) and "this is the content's natural size" (Content).
//
// Weight is normally the proportional share a Grow child takes of a container's
// leftover main-axis space. For overlays it has a second, intentional meaning
// (see resolveLayerSize): a Grow overlay with Weight>=1 fills the whole
// viewport, while Weight<1 sizes to that fraction of the viewport. This dual
// use lets a caller express both "modal that is 60% of the screen"
// (Grow(0.6)) and "full-screen layer" (Grow(1)) without a separate field.
type Size struct {
	Kind   SizeKind
	Value  int
	Weight float64
	// Max caps an exact length (Fixed, Points, token, Content) at this many
	// points; zero is no cap. Set it with AtMost.
	Max int
	// cells is the length in a terminal, when hasCells (Cells).
	cells    int
	hasCells bool
}

// Cells gives s another length in a terminal, n cells: a hairline or a
// half-step gap a GUI draws, which a terminal leaves out (Points(1).Cells(0))
// or gives a whole line. n < 0 takes the length off again.
func (s Size) Cells(n int) Size {
	s.cells, s.hasCells = max(n, 0), n >= 0
	return s
}

// AtMost caps s at points: a panel 84 columns wide but never wider than
// 520pt in a window, where a column's width depends on the font. A
// terminal reads the cap at PointsPerColumn × PointsPerLine, rounding up.
// Auto and Grow sizes otherwise ignore it; an aspect Image applies H.Max to
// its derived Auto height. Points <= 0 removes the cap.
func (s Size) AtMost(points int) Size {
	s.Max = max(points, 0)
	return s
}

func Fixed(n int) Size  { return Size{Kind: SizeFixed, Value: max(n, 0)} }
func Points(n int) Size { return Size{Kind: SizePoints, Value: max(n, 0)} }

// Steps is n layout steps, the unit of Pad and Gap, on either axis: equal
// room across and down in a window, where a column and a line are not
// the same size (a card's inset: Steps(2) beside its content,
// Steps(2).Cells(1) above and below it, so a terminal's taller line is
// not doubled).
func Steps(n int) Size    { return Size{Kind: SizeSteps, Value: max(n, 0)} }
func Grow(w float64) Size { return normalizeSize(Size{Kind: SizeGrow, Weight: w}) }
func Auto() Size          { return Size{Kind: SizeAuto} }

// normalizeSize gives malformed public Size values a deterministic production
// fallback. Fixed/Content counts cannot be negative. Grow weights must be
// finite and non-negative; invalid weights become zero and participate in the
// existing equal-share fallback when every grow weight is zero. Unknown kinds
// behave as Auto. Consumers normalize as well as constructors because callers
// can author Size values directly.
func normalizeSize(s Size) Size {
	s.Max = max(s.Max, 0)
	switch s.Kind {
	case SizeAuto:
		return s
	case SizeFixed, SizeContent, SizePoints, SizeSteps:
		s.Value = max(s.Value, 0)
		return s
	case SizeToken:
		if s.Value <= 0 || s.Value >= int(tokenEnd) {
			return Size{Kind: SizeAuto}
		}
		return s
	case SizeGrow:
		if s.Weight < 0 || math.IsNaN(s.Weight) || math.IsInf(s.Weight, 0) {
			s.Weight = 0
		}
		return s
	default:
		return Size{Kind: SizeAuto}
	}
}

// Node is the primitive layout contract. Implementations should keep the two
// methods separate:
//
//   - Size declares layout intent for each axis. It may return caller-authored
//     constraints from NodeBase (Auto, Fixed, Grow), or measured natural
//     content as SizeContent. It must not depend on a final Rect, because the
//     parent calls Size before it knows the child's allocation.
//
//   - Render draws the node inside the already-solved Rect. It should fill,
//     clip, wrap, border, or join content to fit that rect, but it should not
//     choose its own position or size in the parent.
//
// In other words: Size answers "what space do I need or want?", while Render
// answers "given this exact space, what string do I produce?".
//
// Note on cross-axis geometry: a child whose cross-axis Size is not Fixed
// stretches to fill the parent's cross axis (SizeContent included), so the
// rect recorded for a one-line ID'd Text in a Row spans the row's full
// height. That is correct for painting and coarse hit-testing; pin the
// cross axis with Fixed when a hit target must be exactly content-sized.
type Node interface {
	Size() (w, h Size)
	Render(r Rect) string
}

// NodeBase provides shared geometry for all concrete node types.
// Embed it and override Size/Render as needed.
type NodeBase struct {
	W, H     Size
	Pad      int
	Gap      int
	Bordered bool
	Overlay  bool
	ID       string

	// PadTop/PadRight/PadBottom/PadLeft add per-side padding on top of the
	// symmetric Pad (and inside the border, when Bordered). Extracted after
	// two panes needed asymmetric insets: horizontal-only padding and
	// "no top pad, one-row bottom pad" cannot be said with Pad alone.
	PadTop, PadRight, PadBottom, PadLeft int

	// Chrome, when set on a container, paints the node's own decoration
	// (styled border, background, title) instead of the default Pad/Box
	// fill. It receives the node's full solved rect and is painted before
	// (under) the children. It does not change the layout inset: Pad and
	// the border still declare the space the chrome occupies, so children
	// are placed inside that inset regardless of what Chrome draws. Leaves
	// ignore it — a leaf's Render owns all of its pixels already. Chrome is
	// terminal-only; prefer Box where it can say what is needed.
	Chrome func(r Rect) string

	// Box is the node's semantic decoration: border kind and color, and
	// background. A terminal draws it with box-drawing cells, a GUI as a
	// stroked and filled rect. A border takes one cell of inset per side,
	// exactly like Bordered (which is shorthand for Box{Border:
	// BorderRounded}; Box.Border wins when both are set).
	Box Box

	// Tooltip is help text a GUI shows while the pointer rests on the node
	// (the innermost node with one); the terminal ignores it.
	Tooltip string

	// Access describes the node to assistive technology (VoiceOver) where
	// its kind does not: a row, a tab or a menu item's role, a label for
	// an icon. Most nodes need none (see AccessAuto); the terminal
	// ignores it.
	Access Access

	// Anchor places an Overlay next to the node with this ID instead of
	// centered on the frame: just below it and left-aligned to it, above
	// it when there is no room below, kept inside the frame — for a
	// dropdown or a context menu. An anchor that is not laid out (or an
	// empty one) centers the overlay as usual. In a GUI a bordered
	// overlay's drawn border, not its band, lines up with the anchor's left
	// edge a few points below it.
	Anchor string

	// Beside places an anchored Overlay beside its Anchor instead of below
	// it: its top level with the anchor's, on the anchor's right, or on
	// its left when only that side has room (else the side with more),
	// kept inside the frame — a completion list's documentation. Its
	// height is its own (measured, or H). A bordered overlay's drawn
	// border sits half a border's band from the anchor's edge.
	Beside bool

	// NoPadding disables a GUI host's default component padding. Explicit
	// Pad/PadTop/PadRight/PadBottom/PadLeft still apply. Terminals ignore it.
	NoPadding bool

	// ItemPadding gives a Row/Col the GUI's regular item insets (8pt
	// horizontal, 4pt vertical) when default padding is enabled. Explicit
	// Pad fields or NoPadding override it. Terminal geometry is unchanged.
	ItemPadding bool

	// PanePadding is a pane body's inset (a file tree, a list under a
	// PaneHeader): one layout step on every side in a GUI, so the first
	// row's selection sits as far from the header as from the sides; one
	// column left and right in a terminal, which cannot spare the rows.
	// A PadTop, PadRight, PadBottom or PadLeft replaces only its own
	// side's inset (more room above a list keeps the pane's sides); Pad
	// replaces every side.
	PanePadding bool

	// At places an Overlay with its top-left this far from the frame's
	// top-left, or from its Anchor's when that is laid out, instead of
	// centered or below the Anchor: a dragged item under the pointer, a
	// preview over part of a pane. It is in columns and lines, fractional
	// where the backend has points (a terminal rounds down), and the layer
	// is kept inside the frame. A bordered overlay is not pulled toward its
	// anchor. Placed on a laid-out Anchor, its Grow and Auto lengths share
	// the anchor's size instead of the frame's: Grow(1) covers the anchor,
	// sized in the frame it is drawn in.
	At *Point

	// Over places an anchored Overlay over its Anchor instead of below
	// it: centered on it across and level with its top, at its own size,
	// kept inside the frame — a search field that opens into its results,
	// the panel taking the field's place. A bordered overlay's drawn
	// border sits on the anchor's top edge. Beside wins over Over.
	Over bool
}

func (n NodeBase) noPadding() bool   { return n.NoPadding }
func (n NodeBase) itemPadding() bool { return n.ItemPadding }

// panePadding reports a PanePadding that Pad does not override; its
// explicit sides (paneSides) replace the pane inset only on their side.
func (n NodeBase) panePadding() bool { return n.PanePadding && n.Pad == 0 }

// paneSides is the sides a PanePadding node sets itself (0: the pane's).
func (n NodeBase) paneSides() sides {
	return sides{top: nonNegative(n.PadTop), right: nonNegative(n.PadRight), bottom: nonNegative(n.PadBottom), left: nonNegative(n.PadLeft)}
}

func (n NodeBase) tooltip() string { return n.Tooltip }

type tooltipNode interface{ tooltip() string }

// BorderKind is the line style of a Box border.
type BorderKind int

const (
	BorderNone BorderKind = iota
	BorderRounded
	BorderNormal
)

// Box is a node's decoration. Nil colors mean the backend's default (no
// background; the terminal's default border color). Unknown border kinds
// draw as BorderRounded. Background is behind the node's content: leaf cells
// without a background of their own show it. Selected marks the node as the
// current selection: a GUI highlights it, while the terminal adds nothing
// (the app's markers and styles show selection there). Round asks a GUI to
// round a background's corners (a pill when the box is one line tall); the
// terminal cannot, and draws it square. Title labels a border: the terminal
// writes " Title " in TitleStyle into the top rule after its first rule
// glyph (cut to fit), and a GUI sets it in the top stroke, which breaks
// around it.
//
// Hover is a GUI's fill while the pointer is over the node (it needs an
// ID), fading in and out, under its content and over its Background; the
// terminal draws nothing for it. Backdrop is a picture behind a GUI's box,
// under its Background — a translucent Background over it tints and dims
// it; the terminal draws only the Background.
//
// InsetY draws all of that InsetY points inside the node's rect, top and
// bottom, in a GUI — a gap between the rows of a list without changing
// their layout (clicks in the gap still reach the node); terminals ignore
// it. InsetRight likewise stops it that many points short of the node's
// right side: a gutter beside a card, in the card's node, for what its rows
// put outside it (a setting's reset).
//
// Fill is a background by theme role, for when Background is nil: a GUI
// paints the current theme's color for the role and follows the system's
// light/dark switch, so the app never picks a color that only reads on one
// appearance. Background wins when both are set. A terminal paints Fill
// in true color while the app has a theme (WithTheme or Frame.Theme),
// translucent fills composed over Content; without one its own
// background shows.
type Box struct {
	Border      BorderKind
	BorderColor color.Color
	Background  color.Color
	Selected    bool
	Round       bool
	Title       string
	TitleStyle  TextStyle
	Hover       color.Color
	// Interactive opts a named box into native hover feedback using the
	// theme's text tint when Hover is nil. Explicit Hover wins; transparent
	// disables the fill. Callers remove Interactive when the item is disabled.
	Interactive bool
	Backdrop    *Backdrop
	InsetY      float64
	Fill        Fill
	// Resize marks a named box as a splitter the app drags (a pane
	// border): a window shows a resize pointer along its axis over it. It
	// draws nothing; the app moves the border on MouseMotion.
	Resize Resize
	// ReportLeave sends the app a LeaveEvent when the pointer leaves the
	// named box (a window; terminals do not). It draws nothing.
	ReportLeave bool
	// Edge is a GUI's accent bar along one side of the box, the theme's
	// focus stroke thick in its Accent: an active tab's top, a current
	// row's marker. Terminals draw nothing for it; mark the node another
	// way there (bold, a glyph).
	Edge Side
	// EdgeFill is the Edge band's color role (FillNone: the Accent), for a
	// mark that must not read as focus: FillBorder for the active tab of a
	// pane without focus.
	EdgeFill Fill
	// Flat squares the two corners along one side of a Round box in a
	// GUI: SideBottom rounds only the top corners, for a tab or a tab bar
	// standing on the panel below it. Its hover wash and Edge follow the
	// same shape. Terminals draw every box square.
	Flat Side
	// Tight gives a Round box the theme's control radius in a GUI, as a
	// Flat one has, instead of the larger a plain box takes: a pane among
	// tabs. Terminals draw every box square.
	Tight bool
	// Wash is a translucent color role laid over the box's Fill (and its
	// Edge), in the same shape: FillInactive sets back a background tab on
	// whatever ground it has. A terminal composes it into the background.
	Wash Fill
	// Pill rounds a Round box's ends fully in a GUI, its hover wash too: a
	// circle when it is square, as a small round button. Terminals draw
	// every box square.
	Pill bool
	// InsetRight: see InsetY.
	InsetRight float64
	// InsetX draws the box that many points inside the node's rect left
	// and right, as InsetY does top and bottom: a selection inset from a
	// card's sides while the row keeps its width. Terminals ignore it.
	InsetX float64
	// Focused rings the box as a GUI rings a focused control: the focus
	// of a control made of several nodes (a segmented control's track),
	// one ring around all of it. The controls inside it draw no ring of
	// their own in a GUI; in a terminal, which draws nothing for it, they
	// keep their focus look.
	Focused bool
	// Bleed draws the box, and takes the pointer, that far past the
	// node's rect on its left and right (a Points, Steps or token Size,
	// such as ControlInsetSize; nothing in a terminal), so a box that is
	// invisible at rest (a quiet button's, an action's, a list row's) keeps
	// its ink on the node's own edges, lined up with the text above and
	// below it, while its hover, press, selection and on fills reach out
	// into the gutter around it. The node gives up as much of its side
	// padding (a Button its inset), so its box keeps its size. Leave room
	// for it beside the node. Terminals ignore it.
	Bleed Size
}

// Side is one side of a box (Box.Edge).
type Side int

const (
	// SideNone is no side.
	SideNone Side = iota
	SideTop
	SideBottom
	SideLeft
	SideRight
)

// Resize is the axis a splitter box (Box.Resize) moves along.
type Resize int

const (
	// ResizeNone is not a splitter.
	ResizeNone Resize = iota
	// ResizeColumns is a vertical border dragged left and right.
	ResizeColumns
	// ResizeRows is a horizontal border dragged up and down.
	ResizeRows
)

// Fill is a box background named by its role in the theme rather than by
// color (see Box.Fill).
type Fill int

const (
	// FillNone paints no role background.
	FillNone Fill = iota
	// FillSurface is a raised surface: panels and popovers (Theme.Surface).
	FillSurface
	// FillField is an inset content area: text fields, editors, lists
	// (Theme.Field).
	FillField
	// FillSeparator is a divider line's color (Theme.Border): give the node
	// a hairline size, such as Points(1).
	FillSeparator
)

// Backdrop is a picture filling a box in a GUI: Source blurred by Blur
// points and drawn at Opacity (0 means 1). Sharp (Blur 0), it is cropped to
// cover the box; blurred, all of it is stretched to the box, so a large
// blur leaves every color of it as a soft wash.
type Backdrop struct {
	Source  image.Image
	Blur    float64
	Opacity float64
}

// box resolves the Bordered shorthand into the effective Box.
func (n NodeBase) box() Box {
	b := n.Box
	if b.Border == BorderNone && n.Bordered {
		b.Border = BorderRounded
	}
	return b
}

func (b Box) hasBorder() bool { return b.Border != BorderNone }

func (b Box) hasBackground() bool { return b.Background != nil && b.Background != color.Transparent }

func (b Box) lipglossBorder() lipgloss.Border {
	if b.Border == BorderNormal {
		return lipgloss.NormalBorder()
	}
	return lipgloss.RoundedBorder()
}

func (n NodeBase) Size() (Size, Size) { return n.W, n.H }
func (n NodeBase) GetID() string      { return n.ID }
func (n NodeBase) IsOverlay() bool    { return n.Overlay }

// sides is a per-side cell count (padding or full inset), clockwise from top.
type sides struct{ top, right, bottom, left int }

func (s sides) any() bool  { return s.top > 0 || s.right > 0 || s.bottom > 0 || s.left > 0 }
func (s sides) horiz() int { return satAdd(nonNegative(s.left), nonNegative(s.right)) }
func (s sides) vert() int  { return satAdd(nonNegative(s.top), nonNegative(s.bottom)) }

// clampTo constrains per-side claims to a concrete box without allowing the
// second side to push the first outside it. The order matches Rect.insetBy:
// left/top win when malformed callers claim more than the entire box.
func (s sides) clampTo(width, height int) sides {
	width, height = nonNegative(width), nonNegative(height)
	left := min(nonNegative(s.left), width)
	right := min(nonNegative(s.right), width-left)
	top := min(nonNegative(s.top), height)
	bottom := min(nonNegative(s.bottom), height-top)
	return sides{top: top, right: right, bottom: bottom, left: left}
}

// padSides is the node's padding per side: symmetric Pad plus the per-side
// extras (border excluded).
func (n NodeBase) padSides() sides {
	if n.panePadding() {
		s := n.paneSides()
		if s.right == 0 {
			s.right = 1
		}
		if s.left == 0 {
			s.left = 1
		}
		return s
	}
	pad := max(n.Pad, 0)
	return sides{
		top:    satAdd(pad, nonNegative(n.PadTop)),
		right:  satAdd(pad, nonNegative(n.PadRight)),
		bottom: satAdd(pad, nonNegative(n.PadBottom)),
		left:   satAdd(pad, nonNegative(n.PadLeft)),
	}
}

// insetSides is the full per-side layout inset: padding plus the border cell.
func (n NodeBase) insetSides() sides {
	s := n.padSides()
	if n.box().hasBorder() {
		s.top = satAdd(s.top, 1)
		s.right = satAdd(s.right, 1)
		s.bottom = satAdd(s.bottom, 1)
		s.left = satAdd(s.left, 1)
	}
	return s
}

func (n NodeBase) chrome() func(Rect) string { return n.Chrome }

// fractionOf returns floor(total*ratio), clamped to total. Keeping the
// conversion behind an explicit cap avoids converting 2^wordsize to a
// negative int when float64 rounds MaxInt up to the next power of two.
func fractionOf(total int, ratio float64) int {
	if total <= 0 || ratio <= 0 || math.IsNaN(ratio) {
		return 0
	}
	if ratio >= 1 || math.IsInf(ratio, 1) {
		return total
	}
	v := float64(total) * ratio
	if v >= float64(total) {
		return total
	}
	return int(v)
}

// --- Rendering helpers ---

// fillBox renders content into r inside pad and box: the terminal painting
// of a node's Box, padding, and content.
func fillBox(content string, r Rect, pad sides, box Box) string {
	if r.W <= 0 || r.H <= 0 {
		return ""
	}
	if !box.hasBorder() && !pad.any() && !box.hasBackground() {
		if out, ok := fillPlain(content, r.W, r.H); ok {
			return out
		}
	}

	return fillStyled(content, r, pad, box)
}

// fillStyled is fillBox through Lip Gloss, for any content and chrome.
func fillStyled(content string, r Rect, pad sides, box Box) string {
	bordered := box.hasBorder()
	// Lip Gloss Width/Height are *minimum* total-frame sizes; when
	// content+padding+border exceed them, MaxWidth/MaxHeight hard-truncate —
	// eating the bottom/right chrome. Clipping the content to the inner box
	// first means the frame can never overflow, so borders and padding stay
	// intact no matter what the caller hands in.
	borderWidth, borderHeight := 0, 0
	if bordered {
		borderWidth = min(2, r.W)
		borderHeight = min(2, r.H)
	}
	pad = pad.clampTo(r.W-borderWidth, r.H-borderHeight)
	inset := pad
	if bordered {
		inset.top = satAdd(inset.top, 1)
		inset.right = satAdd(inset.right, 1)
		inset.bottom = satAdd(inset.bottom, 1)
		inset.left = satAdd(inset.left, 1)
	}
	content = clipToBox(content, r.W-inset.horiz(), r.H-inset.vert())

	style := lipgloss.NewStyle().Width(r.W).Height(r.H).MaxWidth(r.W).MaxHeight(r.H)
	if box.hasBackground() {
		style = style.Background(box.Background)
	}
	if pad.any() {
		style = style.Padding(pad.top, pad.right, pad.bottom, pad.left)
	}
	if bordered {
		style = style.Border(box.lipglossBorder())
		if box.BorderColor != nil {
			style = style.BorderForeground(box.BorderColor)
		}
	}

	out := style.Render(content)
	if bordered && box.Title != "" {
		out = titled(out, r.W, box)
	}
	return out
}

// fillPlain is fillBox without chrome, for content whose lines each end in
// the plain style they began in: clipped and padded with spaces, with no
// wrapping or restyling to work out. ok is false for other content.
func fillPlain(content string, w, h int) (out string, ok bool) {
	var b strings.Builder
	b.Grow(len(content) + h*(w/2+1))
	for y := range h {
		if y > 0 {
			b.WriteByte('\n')
		}
		var line string
		line, content, _ = strings.Cut(content, "\n")
		if !plainEnds(line) {
			return "", false
		}
		width := ansi.StringWidth(line)
		if width > w {
			line = ansi.Truncate(line, w, "")
			width = ansi.StringWidth(line)
		}
		b.WriteString(line)
		for ; width < w; width++ {
			b.WriteByte(' ')
		}
	}
	return b.String(), true
}

// plainEnds reports a line that is printable text and SGR sequences, the
// last of them a reset.
func plainEnds(line string) bool {
	styled := false
	for i := 0; i < len(line); {
		c := line[i]
		switch {
		case c == '\x1b':
			if i+1 >= len(line) || line[i+1] != '[' {
				return false
			}
			end := i + 2
			for end < len(line) && (line[end] >= '0' && line[end] <= '9' || line[end] == ';' || line[end] == ':') {
				end++
			}
			if end >= len(line) || line[end] != 'm' {
				return false
			}
			styled = line[i+2:end] != "" && line[i+2:end] != "0"
			i = end + 1
		case c < ' ' || c == 0x7f:
			return false
		case c < utf8.RuneSelf:
			i++
		default:
			r, size := utf8.DecodeRuneInString(line[i:])
			if r == utf8.RuneError || !unicode.IsPrint(r) || unicode.IsMark(r) {
				return false // a stray byte, a control, or what joins or spaces text
			}
			i += size
		}
	}
	return !styled
}

// titled writes box's title into the top rule of a bordered block w cells
// wide, after the corner and one rule glyph; a block too narrow for a
// title character keeps its rule.
func titled(block string, w int, box Box) string {
	avail := w - 3 // corner, rule glyph, ..., corner
	if avail < 1 {
		return block
	}
	title := box.TitleStyle.Render(" " + box.Title + " ")
	if lipgloss.Width(title) > avail {
		title = ansi.Truncate(title, avail, "")
	}
	b := box.lipglossBorder()
	rule := lipgloss.NewStyle()
	if box.BorderColor != nil {
		rule = rule.Foreground(box.BorderColor)
	}
	top := rule.Render(b.TopLeft+b.Top) + title + rule.Render(strings.Repeat(b.Top, avail-lipgloss.Width(title))+b.TopRight)
	if i := strings.IndexByte(block, '\n'); i >= 0 {
		return top + block[i:]
	}
	return top
}

// clipToBox truncates content to at most h lines of w visible columns.
func clipToBox(s string, w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for i, line := range lines {
		if lipgloss.Width(line) > w {
			lines[i] = ansi.Truncate(line, w, "")
		}
	}
	return strings.Join(lines, "\n")
}

// --- Container interfaces for introspection (Solve, overlay pass) ---

type childContainer interface {
	GetChildren() []Node
	IsHorizontal() bool
}

// --- Solve (for hit-testing) ---

// Solve returns the id→rect geometry for a tree without painting. It is the
// geometry-only mode of the shared walk (buf nil), so its rects are identical
// to the ones SolveAndCompose records while composing.
func Solve(root Node, width, height int) map[string]Rect {
	rects, _ := SolveWithDiagnostics(root, width, height)
	return rects
}

// SolveWithDiagnostics returns geometry and reports repeated non-empty IDs in
// deterministic traversal order. Duplicate IDs retain the existing last-node-
// wins map behavior; empty IDs are intentionally ignored.
func SolveWithDiagnostics(root Node, width, height int) (map[string]Rect, []DuplicateIDDiagnostic) {
	if width <= 0 || height <= 0 {
		return map[string]Rect{}, nil
	}
	s := solveTree[int](cells{}, root, width, height, nil)
	return cellRects(s), cellDiagnostics(s)
}

// --- Overlay helpers ---

func isOverlay(n Node) bool {
	o, ok := n.(interface{ IsOverlay() bool })
	return ok && o.IsOverlay()
}

// --- Small helpers ---

func getAnchor(n Node) string {
	if a, ok := n.(interface{ anchor() string }); ok {
		return a.anchor()
	}
	return ""
}

func (n NodeBase) anchor() string { return n.Anchor }

func getAt(n Node) *Point {
	if a, ok := n.(interface{ at() *Point }); ok {
		return a.at()
	}
	return nil
}

func (n NodeBase) at() *Point { return n.At }

func (n NodeBase) beside() bool { return n.Beside }

func (n NodeBase) over() bool { return n.Over }

func getOver(n Node) bool {
	if b, ok := n.(interface{ over() bool }); ok {
		return b.over()
	}
	return false
}

func getBeside(n Node) bool {
	if b, ok := n.(interface{ beside() bool }); ok {
		return b.beside()
	}
	return false
}

// Point is a position in columns and lines (NodeBase.At).
type Point struct{ X, Y float64 }

func getID(n Node) string {
	if ider, ok := n.(interface{ GetID() string }); ok {
		return ider.GetID()
	}
	return ""
}

func getAlign(n Node) Align {
	type aligner interface{ GetAlign() Align }
	if a, ok := n.(aligner); ok {
		return a.GetAlign()
	}
	return AlignStretch
}

func getGap(n Node) int {
	type gapper interface{ GetGap() int }
	if g, ok := n.(gapper); ok {
		return max(g.GetGap(), 0)
	}
	return 0
}

func getInsetSides(n Node) sides {
	type inser interface{ insetSides() sides }
	if ins, ok := n.(inser); ok {
		return ins.insetSides()
	}
	return sides{}
}
