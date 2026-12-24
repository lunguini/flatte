package layout

import (
	"image/color"
	"strings"
	"sync/atomic"

	"charm.land/lipgloss/v2"

	"github.com/lunguini/flatte/theme"
)

// TextColor is a text color by its role in the theme (TextStyle.Color).
type TextColor int

const (
	// ColorDefault is the text role's own color.
	ColorDefault TextColor = iota
	ColorPrimary
	ColorSecondary
	ColorMuted
	ColorDisabled
	ColorAccent
	// ColorOnAccent is text on a FillAccent box.
	ColorOnAccent
	ColorInfo
	ColorSuccess
	ColorWarning
	ColorDanger
	// The hues below say what kind a thing is (a file's icon), not how it
	// is doing: quieter than the status colors, and moved toward the text
	// color where a theme's surfaces need it to be seen. A terminal without
	// a theme keeps its own color for them.
	ColorBlue
	ColorCyan
	ColorGreen
	ColorYellow
	ColorOrange
	ColorRed
	ColorPink
	ColorPurple
	ColorSlate
)

// hues are ColorBlue through ColorSlate on a light and on a dark palette.
var hues = [...][2]color.NRGBA{
	{theme.Hex("#2f6fb0"), theme.Hex("#6fa8dc")},
	{theme.Hex("#1b7f95"), theme.Hex("#5fb8c9")},
	{theme.Hex("#1f7f55"), theme.Hex("#5db990")},
	{theme.Hex("#846a00"), theme.Hex("#d6c06a")},
	{theme.Hex("#b0561f"), theme.Hex("#dc8f66")},
	{theme.Hex("#b03a3a"), theme.Hex("#dd7d79")},
	{theme.Hex("#a83e78"), theme.Hex("#d88ab2")},
	{theme.Hex("#6a50b8"), theme.Hex("#a998e4")},
	{theme.Hex("#5f7388"), theme.Hex("#8fa3b8")},
}

// hueContrast is the least a hue has on the surfaces icons lie on (WCAG's
// for graphics).
const hueContrast = 3

// hueOf is hue c in p: nearer p's text color until every surface shows it.
func hueOf(p *theme.Palette, c TextColor) color.NRGBA {
	at := 0
	if isDark(p) {
		at = 1
	}
	base := hues[c-ColorBlue][at]
	out := base
	for t := 0.0; t < 1; t += 0.1 {
		out = theme.Mix(base, p.Text, t)
		if min(theme.Contrast(out, p.Chrome), theme.Contrast(out, p.Content), theme.Contrast(out, p.Raised),
			theme.Contrast(out, theme.Over(p.RowFill(true), p.Chrome)), theme.Contrast(out, theme.Over(p.RowFill(false), p.Chrome))) >= hueContrast {
			break
		}
	}
	return out
}

// The fills below follow FillSeparator; see theme.Palette for each one's
// purpose.
const (
	// FillCanvas is the window ground behind panes.
	FillCanvas Fill = iota + FillSeparator + 1
	// FillChrome is headers, sidebars, pane headers and status bars.
	FillChrome
	// FillContent is where work is read: editors, terminals, lists, pages.
	FillContent
	// FillRaised is popovers and menus.
	FillRaised
	// FillAccent is a primary button or an accent badge, in the palette's
	// AccentFill (text on it: ColorOnAccent).
	FillAccent
	// FillSelection is the selected row in the focused pane.
	FillSelection
	// FillSelectionInactive is the selected row in a pane without focus.
	FillSelectionInactive
	// FillPressed is a pressed or toggled-on control's wash.
	FillPressed
	FillInfoTint
	FillSuccessTint
	FillWarningTint
	FillDangerTint
	FillCurrentLine
	FillMatch
	FillDiffAdd
	FillDiffAddWord
	FillDiffDel
	FillDiffDelWord
	FillDiffFold
	FillDiffBlank
	// FillGlass is white glass for a control that sits on a translucent
	// window's chrome (a side bar's buttons, a title bar field), so it
	// reads the same whatever shows through: white at GlassLight on a
	// light palette, a faint white wash at GlassDark on a dark one.
	FillGlass
	// FillBorder is a control's border color: a neutral mark that does not
	// read as focus (an unfocused pane's active tab edge).
	FillBorder
	// FillShade is a wash of white for a pane's body, so the pane and the
	// header on it rise off the window ground as an island: it lifts what
	// is under it, a translucent window's blur too, by ShadeLight (nearly
	// opaque, a light palette's content white) or ShadeDark (a faint lift).
	FillShade
	// FillInactive is a wash that sets back what is not current, over any
	// surface: a tab strip's background tabs, so the shown tab alone keeps
	// its surface (gray on a light palette, a lighter gray on a dark one).
	FillInactive
	// FillSelectionRaised is the selected row on a raised card in a pane
	// without focus: the palette's SelectionInactive, which stands off a
	// card and a popover as it does off the content (theme.
	// SelectionInactiveContrast), or a window's quieter wash (theme.
	// Palette.RowFill). Kept so callers need not know that.
	FillSelectionRaised
	// FillTint is the palette's Tint: a quiet wash that shapes a group
	// (a card of settings, of sessions) on any surface without an outline,
	// darker than what is under it in light and lighter in dark.
	FillTint
	// FillLift is the palette's Lift: a control's own surface (a chip, a
	// segmented control's options), lighter than what it sits on in both
	// appearances; a window draws a soft shadow under it on a light
	// palette, where it is white on white.
	FillLift
	// FillInset is the palette's Inset: a control's chosen, pressed or on
	// state (a chosen segment, a toggle button that is on), darker than
	// what it covers in both appearances.
	FillInset
	// FillAccentMark is the palette's Accent as a fill with nothing on
	// it: an insertion line, a thin indicator bar. Unlike FillAccent it
	// stays the light accent in dark, where a thin mark needs to stand out.
	FillAccentMark
	// FillRowEdge is the leading mark on the active selection.
	FillRowEdge
)

// FillGlass's white opacities: 80% on a light palette, 8% on a dark one.
const (
	GlassLight = 0xcc
	GlassDark  = 0x14
)

// FillShade's white opacities: 85% on a light palette, 5% on a dark one.
const (
	ShadeLight = 0xd9
	ShadeDark  = 0x0d
)

// FillColor is f's color in p; ok is false for FillNone and unknown fills.
// FillSurface is Raised, FillField is Field, FillSeparator is Divider.
func FillColor(p *theme.Palette, f Fill) (c color.NRGBA, ok bool) {
	switch f {
	case FillSurface, FillRaised:
		return p.Raised, true
	case FillField:
		return p.Field, true
	case FillSeparator:
		return p.Divider, true
	case FillCanvas:
		return p.Canvas, true
	case FillChrome:
		return p.Chrome, true
	case FillContent:
		return p.Content, true
	case FillAccent:
		return p.Fill(), true
	case FillSelection:
		return p.SelectionActive, true
	case FillSelectionInactive:
		return p.SelectionInactive, true
	case FillSelectionRaised:
		return p.SelectionInactive, true
	case FillPressed:
		return p.Pressed, true
	case FillInactive:
		return p.Inactive, true
	case FillTint:
		return p.Tint, true
	case FillLift:
		return p.Lift, true
	case FillInset:
		return p.Inset, true
	case FillRowEdge:
		if p.RowEdge.A != 0 {
			return p.RowEdge, true
		}
		return p.Accent, true
	case FillAccentMark:
		return p.Accent, true
	case FillInfoTint:
		return p.InfoTint, true
	case FillSuccessTint:
		return p.SuccessTint, true
	case FillWarningTint:
		return p.WarningTint, true
	case FillDangerTint:
		return p.DangerTint, true
	case FillCurrentLine:
		return p.CurrentLine, true
	case FillMatch:
		return p.Match, true
	case FillDiffAdd:
		return p.Diff.Add, true
	case FillDiffAddWord:
		return p.Diff.AddWord, true
	case FillDiffDel:
		return p.Diff.Del, true
	case FillDiffDelWord:
		return p.Diff.DelWord, true
	case FillDiffFold:
		return p.Diff.Fold, true
	case FillDiffBlank:
		return p.Diff.Blank, true
	case FillBorder:
		return p.ControlBorder, true
	case FillShade:
		if isDark(p) {
			return color.NRGBA{0xff, 0xff, 0xff, ShadeDark}, true
		}
		return color.NRGBA{0xff, 0xff, 0xff, ShadeLight}, true
	case FillGlass:
		if isDark(p) {
			return color.NRGBA{0xff, 0xff, 0xff, GlassDark}, true
		}
		return color.NRGBA{0xff, 0xff, 0xff, GlassLight}, true
	}
	return color.NRGBA{}, false
}

// isDark reports a dark palette: white reads better on its Content than
// black.
func isDark(p *theme.Palette) bool {
	return theme.Contrast(color.NRGBA{0xff, 0xff, 0xff, 0xff}, p.Content) > theme.Contrast(color.NRGBA{0, 0, 0, 0xff}, p.Content)
}

// TextColorOf is the color s's text draws in from p: Fg when set, else
// its Color role, else its text role's (body and strong text primary,
// meta and subtle secondary, captions muted).
func TextColorOf(p *theme.Palette, s TextStyle) color.Color {
	if s.Fg != nil {
		return s.Fg
	}
	switch s.Color {
	case ColorPrimary:
		return p.Text
	case ColorSecondary:
		return p.TextSecondary
	case ColorMuted:
		return p.TextMuted
	case ColorDisabled:
		return p.TextDisabled
	case ColorAccent:
		return p.Accent
	case ColorOnAccent:
		return p.OnAccent
	case ColorInfo:
		return p.Info
	case ColorSuccess:
		return p.Success
	case ColorWarning:
		return p.Warning
	case ColorDanger:
		return p.Danger
	}
	if s.Color >= ColorBlue && s.Color <= ColorSlate {
		return hueOf(p, s.Color)
	}
	switch s.Role {
	case TextSubtle, TextMeta:
		return p.TextSecondary
	case TextCaption:
		return p.TextMuted
	}
	return p.Text
}

// TextLook is how a renderer sets a TextStyle in a theme (TextStyle.Look).
type TextLook struct {
	// Style is the style with its role's size, weight and color filled
	// in, its Role left one a renderer has a font for: Body, Title, Subtle
	// or Code. Fg stays nil for text in the renderer's own text color.
	Style TextStyle
	// Tracking is the letter spacing, in ems of the size (a caption's).
	Tracking float64
	// Upper is text drawn in upper case (a caption; a Label's text
	// already is, so a renderer measures what it draws).
	Upper bool
}

// Look is the one place the text roles are decided, for the window
// painters and terminal cells alike: captions and meta a size from ts and
// a color from p (muted, secondary), captions upper case, tracked and
// bold at a semibold weight, strong text bold, page titles a title at
// their size, and a Color role an explicit Fg. A Size, Bold or Fg already
// set wins. Body, title, subtle and code text keep their role, so the
// renderer's own fonts apply.
func (s TextStyle) Look(p *theme.Palette, ts theme.TypeScale) TextLook {
	l := TextLook{Upper: s.upper()}
	size := func(spec theme.TextSpec) {
		if s.Size == 0 {
			s.Size = spec.Size
		}
	}
	switch s.Role {
	case TextCaption:
		size(ts.Caption)
		s.Bold = s.Bold || ts.Caption.Weight >= 600
		l.Tracking = ts.Caption.Tracking
		s.Role = TextBody
		if s.Fg == nil && s.Color == ColorDefault {
			s.Fg = p.TextMuted
		}
	case TextMeta:
		size(ts.Meta)
		s.Role = TextBody
		if s.Fg == nil && s.Color == ColorDefault {
			s.Fg = p.TextSecondary
		}
	case TextStrong:
		s.Bold = true
		s.Role = TextBody
	case TextPageTitle:
		size(ts.PageTitle)
		s.Role = TextTitle
	}
	if s.Fg == nil && s.Color != ColorDefault {
		s.Fg = TextColorOf(p, s)
	}
	l.Style = s
	return l
}

// upper reports text of the style drawn in upper case: a caption.
func (s TextStyle) upper() bool { return s.Role == TextCaption }

// cellType is the type scale terminal cells decide weights from.
var cellType = theme.Default().Type

// cellPalette is the palette terminal cells resolve roles from; nil keeps
// the terminal's own colors (the look before themes).
var cellPalette atomic.Pointer[theme.Palette]

// UseCellTheme makes terminal cells resolve text and fill roles from p in
// true color (nil: back to the terminal's own palette). Hosts call it with
// the app's theme (flatte.WithTheme); a window resolves roles itself.
func UseCellTheme(p *theme.Palette) { cellPalette.Store(p) }

// themed is s's terminal style with p's colors: weights and case by role
// (Look; titles bold, as a terminal has no title font), colors by role.
func (s TextStyle) themed(st lipgloss.Style, p *theme.Palette) lipgloss.Style {
	st = st.Foreground(TextColorOf(p, s))
	l := s.Look(p, cellType)
	if l.Style.Bold || l.Style.Role == TextTitle {
		st = st.Bold(true)
	}
	if l.Upper {
		st = st.Transform(strings.ToUpper)
	}
	if s.Bg != nil {
		st = st.Background(s.Bg)
	}
	if s.Italic {
		st = st.Italic(true)
	}
	if s.Underline {
		st = st.Underline(true)
	}
	if s.Strikethrough {
		st = st.Strikethrough(true)
	}
	return st
}

// cellBox is b as terminal cells paint it: with a theme, a Fill (or a
// Selected box's selection) becomes its background, translucent fills
// composed over the content surface.
func cellBox(b Box) Box {
	p := cellPalette.Load()
	if p == nil || b.hasBackground() {
		return b
	}
	f := b.Fill
	if f == FillNone && b.Selected {
		f = FillSelection
	}
	c, ok := FillColor(p, f)
	if ok && c.A < 0xff {
		under := p.Content
		if f == FillShade { // it lies on the window's ground
			under = p.Chrome
		}
		c = theme.Over(c, under)
	}
	if w, washed := FillColor(p, b.Wash); washed {
		if !ok {
			c, ok = p.Content, true
		}
		c = theme.Over(w, c)
	}
	if ok {
		b.Background = c
	}
	return b
}
