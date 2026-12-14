package layout

import (
	"image/color"
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

// Controls are the interactive leaves: Button, Toggle, and Slider. Each has
// a terminal spelling and a native rendering in a GUI, where the host also
// shows hover and press itself (no app state). They hold no interaction
// state of their own: give a control an ID, and clicks on it arrive as
// MouseEvents targeting that ID; keys are the app's (Enter or Space on the
// control it has focused). Focused draws the focus look; Disabled draws a
// dimmed one — the app ignores a disabled control's events.

// Button is a push button. The terminal draws "[ Label ]" in Style — bold
// when Default (the primary action), the label reversed when Focused,
// subtle when Disabled; a GUI draws a bezel, filled with the accent when
// Default (Style's Bg and Fg, when set, are a Default button's fill and
// label colors). On Auto axes it is its spelling wide and one line tall.
//
// With an Icon, a GUI draws the icon's shape centered in the button instead
// of the Label, which stays its terminal spelling (as an Icon's Text): give
// it Points sizes for a square, which a Default button draws as a circle.
// Plain draws no bezel until the pointer is over it (a toolbar button), and
// in the terminal spaces instead of the brackets. An icon button's terminal
// brackets are tight ("[▶]"), so it fits a square of its own. A terminal
// icon button with two or more lines inside its padding and border centers
// its Label there, and a terminal that shows images draws the icon's shape
// over it, as large as the space allows, in Style's color (reversed when
// Focused).
//
// Chevron, IconChevronDown or IconChevronUp, ends a label button with a
// menu's mark (a Select, a dropdown): " ▾" or " ▴" after the Label in the
// terminal; in a GUI a chevron in a slot of its own, its ink the
// button's right inset (the label's own inset) from the right edge and
// the same inset after the label, in the label's color
// (ControlOp.Chevron). The label starts at its inset however wide the
// button is, as a pop-up button's does. Other values, and icon buttons, draw
// none.
type Button struct {
	NodeBase
	Label                      string
	Style                      TextStyle
	Default, Disabled, Focused bool
	Icon                       IconName
	Plain                      bool
	Chevron                    IconName
}

// chevron is the menu mark the button ends in: IconChevronDown or
// IconChevronUp, else IconNone.
func (b Button) chevron() IconName {
	if b.Icon != IconNone || (b.Chevron != IconChevronDown && b.Chevron != IconChevronUp) {
		return IconNone
	}
	return b.Chevron
}

// text is the button's terminal label: its Label and its menu mark.
func (b Button) text() string {
	switch b.chevron() {
	case IconChevronDown:
		return b.Label + " ▾"
	case IconChevronUp:
		return b.Label + " ▴"
	}
	return b.Label
}

// ToggleKind is how a Toggle looks: they differ in look only.
type ToggleKind int

const (
	// ToggleCheckbox is "[x] Label" / "[ ] Label".
	ToggleCheckbox ToggleKind = iota
	// ToggleSwitch is "[ ●] Label" (on) / "[○ ] Label" (off).
	ToggleSwitch
	// ToggleRadio is "(•) Label" / "( ) Label"; one-of-many is the app's.
	ToggleRadio
)

// Toggle is an on/off control: a checkbox, a switch, or a radio button,
// with its label. The terminal draws the indicator then the label in
// Style (the indicator reversed when Focused, all subtle when Disabled); a
// GUI draws a native indicator. On Auto axes it is its spelling wide and
// one line tall.
type Toggle struct {
	NodeBase
	Kind                       ToggleKind
	Label                      string
	Style                      TextStyle
	Checked, Disabled, Focused bool
}

// Slider is a value from 0 to 1 along a track: the terminal draws ━ up to a
// ● knob and ─ after it, across its width (the knob reversed when Focused);
// a GUI draws a native slider. Fill colors the filled part (nil: the
// default). On Auto axes it fills the width and is one line tall. Map a
// click or drag to a value with ValueAt.
//
// Steps, above 1, makes it stop at that many evenly spaced values (0,
// 1/(Steps-1), …, 1): ValueAt and Stop snap to the nearest, Value draws
// snapped, and a window marks each stop on the track.
type Slider struct {
	NodeBase
	Value             float64
	Fill              color.Color
	Disabled, Focused bool
	Steps             int
}

// ValueAt is the value a press or drag at column x of a slider width
// columns wide asks for (x and width as in its rect, so x is node-local):
// the first column is 0, the last 1, snapped to a stop with Steps.
func (s Slider) ValueAt(x, width int) float64 {
	if width <= 1 {
		return 0
	}
	return s.snap(float64(x) / float64(width-1))
}

// Stop is the index (0 to Steps-1) of the stop nearest v; 0 without
// Steps.
func (s Slider) Stop(v float64) int {
	if s.Steps < 2 {
		return 0
	}
	return int(math.Round(s.snap(v) * float64(s.Steps-1)))
}

// snap is v clamped to 0..1 (NaN as 0) and, with Steps, moved to the
// nearest stop.
func (s Slider) snap(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	v = min(max(v, 0), 1)
	if s.Steps > 1 {
		n := float64(s.Steps - 1)
		v = math.Round(v*n) / n
	}
	return v
}

// value is Value as it draws: clamped to 0..1, NaN as 0, snapped to a stop.
func (s Slider) value() float64 { return s.snap(s.Value) }

func (b Button) spelling() string {
	open, closing := b.ends()
	return open + b.text() + closing
}

// ends are the terminal's brackets around a button's label: "[ " and " ]",
// tight for an icon button ("[▶]"), and spaces for a Plain one — unless it
// pads its sides, which already keep its label from its edges (a segmented
// control's option).
func (b Button) ends() (open, closing string) {
	switch {
	case b.Plain:
		if b.padSides().horiz() > 0 {
			return "", ""
		}
		return " ", " "
	case b.Icon != IconNone:
		return "[", "]"
	}
	return "[ ", " ]"
}

func (t Toggle) indicator() string {
	switch t.Kind {
	case ToggleSwitch:
		if t.Checked {
			return "[ ●]"
		}
		return "[○ ]"
	case ToggleRadio:
		if t.Checked {
			return "(•)"
		}
		return "( )"
	}
	if t.Checked {
		return "[x]"
	}
	return "[ ]"
}

func (t Toggle) spelling() string {
	if t.Label == "" {
		return t.indicator()
	}
	return t.indicator() + " " + t.Label
}

// lineSize is a one-line leaf text cells wide.
func lineSize(nb NodeBase, text string) (Size, Size) {
	w, h := nb.Size()
	ins := nb.insetSides()
	if w.Kind == SizeAuto {
		w = Size{Kind: SizeContent, Value: satAdd(ansi.StringWidth(text), ins.horiz())}
	}
	if h.Kind == SizeAuto {
		h = Size{Kind: SizeContent, Value: satAdd(1, ins.vert())}
	}
	return w, h
}

func (b Button) Size() (Size, Size) { return lineSize(b.NodeBase, b.spelling()) }
func (t Toggle) Size() (Size, Size) { return lineSize(t.NodeBase, t.spelling()) }

func (s Slider) Size() (Size, Size) {
	w, h := lineSize(s.NodeBase, "")
	if sw, _ := s.NodeBase.Size(); sw.Kind == SizeAuto {
		w = Grow(1)
	}
	return w, h
}

// controlStyle is a control's terminal style: subtle when disabled.
func controlStyle(s TextStyle, disabled bool) lipgloss.Style {
	if disabled {
		s.Role, s.Fg = TextSubtle, nil
	}
	return s.lipgloss()
}

func (b Button) Render(r Rect) string {
	return fillBox(b.styledSpelling(), r, b.padSides(), b.box())
}

// styledSpelling is the button's terminal spelling in its style.
func (b Button) styledSpelling() string {
	st := b.Style
	st.Bold = st.Bold || b.Default
	base := controlStyle(st, b.Disabled)
	label := base.Render(b.text())
	if b.Focused && !b.Disabled {
		label = base.Reverse(true).Render(b.text())
	}
	open, closing := b.ends()
	return base.Render(open) + label + base.Render(closing)
}

// renderWithColorProfile centers an icon button's Label in the room its
// shape is drawn in; otherwise, as Render.
func (b Button) renderWithColorProfile(r Rect, profile colorprofile.Profile) string { //nolint:unparam // profile ignored: buttons skip color downsampling (tracked)
	_, content, ok := b.terminalIcon(r)
	if !ok {
		return b.Render(r)
	}
	label := lipgloss.Place(content.W, content.H, lipgloss.Center, lipgloss.Center, b.styledSpelling())
	return fillBox(label, r, b.padSides(), b.box())
}

// terminalIcon is the shape a terminal draws for an icon button in r, and
// the cells it fills; false when the button has no shape or too little
// room (one line inside its padding and border), so it shows its Label.
func (b Button) terminalIcon(r Rect) (vectorIcon, Rect, bool) {
	content := r.insetBy(b.insetSides())
	if b.Icon == IconNone || content.W < 2 || content.H < 2 {
		return vectorIcon{}, Rect{}, false
	}
	if _, ok := vectorIconGeometry(b.Icon); !ok {
		return vectorIcon{}, Rect{}, false
	}
	return vectorIcon{Name: b.Icon, Color: b.iconColor(), Invert: b.Focused && !b.Disabled}, content, true
}

// iconColor is the color a terminal draws an icon button's shape in: its
// Style's Fg, or the terminal's subtle or default text color as near as an
// RGB value goes.
func (b Button) iconColor() color.RGBA {
	switch {
	case b.Disabled || b.Style.Fg == nil && b.Style.Role == TextSubtle:
		return color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}
	case b.Style.Fg != nil:
		r, g, bl, _ := b.Style.Fg.RGBA()
		return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(bl >> 8), A: 0xff}
	}
	return color.RGBA{R: 0xe4, G: 0xe4, B: 0xe4, A: 0xff}
}

func (t Toggle) Render(r Rect) string {
	base := controlStyle(t.Style, t.Disabled)
	ind := base.Render(t.indicator())
	if t.Focused && !t.Disabled {
		ind = base.Reverse(true).Render(t.indicator())
	}
	text := ind
	if t.Label != "" {
		text += base.Render(" " + t.Label)
	}
	return fillBox(text, r, t.padSides(), t.box())
}

func (s Slider) Render(r Rect) string {
	inner := r.insetBy(s.insetSides())
	if inner.W <= 0 {
		return fillBox("", r, s.padSides(), s.box())
	}
	knob := int(math.Round(s.value() * float64(inner.W-1)))
	fill := s.Fill
	if s.Disabled {
		fill = nil
	}
	knobStyle := lipgloss.NewStyle()
	if fill != nil {
		knobStyle = knobStyle.Foreground(fill)
	}
	if s.Focused && !s.Disabled {
		knobStyle = knobStyle.Reverse(true)
	}
	track := TextStyle{Role: TextSubtle}.lipgloss()
	bar := tinted(strings.Repeat("━", knob), fill) + knobStyle.Render("●") + track.Render(strings.Repeat("─", inner.W-1-knob))
	return fillBox(bar, r, s.padSides(), s.box())
}
