// Command flat-design is Flatte's design system shown by Flatte itself: the
// palettes, the type scale, the spacing, size, radius and stroke scales,
// the icons, every flatui/kit component and control in its states, and an
// app shell, restyled live by the toolbar's theme, density, shape, accent
// and appearance dials, in a terminal (themed cells), with -gui in a native
// window, and compiled to WebAssembly on a browser canvas.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/theme"
	"github.com/lunguini/flatte/window"
)

// Pages, in the sidebar's order.
const (
	pageColors = iota
	pageType
	pageShape
	pageIcons
	pageComponents
	pageShell
	pageCount
)

var pageNames = [pageCount]string{"Colors", "Type", "Space & shape", "Icons", "Components", "App shell"}
var pageGlyphs = [pageCount]layout.IconName{layout.IconCircle, layout.IconText, layout.IconPanelBottom, layout.IconAsterisk, layout.IconPuzzle, layout.IconSidebarLeft}

// sections are the Components page's sections, which the sidebar lists in
// place of the page: a click scrolls to one.
var sections = []struct {
	id, title string
	icon      layout.IconName
}{
	{"sec:actions", "Actions", layout.IconPlay},
	{"sec:inputs", "Inputs", layout.IconCheck},
	{"sec:collections", "Collections", layout.IconOutline},
	{"sec:structure", "Structure", layout.IconFolders},
	{"sec:feedback", "Feedback", layout.IconInfo},
}

// Layout IDs.
const (
	idSidebar  = "sidebar"
	pagePrefix = "page:"
	navPrefix  = "nav:"
	idTheme    = "theme"
	idDensity  = "density"
	idShape    = "shape"
	idAccent   = "accent"
	idMode     = "mode"
	rowPrefix  = "row:"
	tabPrefix  = "tab:"
	idChoice   = "choice"
	idIndent   = "indent"
	idWrap     = "wrap"
	idPopover  = "popover"
	idOpen     = "open"
	idQuery    = "query"
	idNotes    = "notes"
	idFont     = "font"
	idRadio    = "radio:"
	idVolume   = "volume"
	idCase     = "toggle:case"
	idWords    = "toggle:words"
	idSelect   = "appearance"
	idFiles    = "files"
)

// appearanceNames are the dropdown demo's choices.
var appearanceNames = []string{"System", "Light", "Dark"}

// controls are the focusable demo controls, in Tab order (the page's).
var controls = []string{"primary", "secondary", "quiet", "danger", "icon", idCase, idWords, idQuery, idNotes, idSelect, "check:format", "check:trim",
	idRadio + "0", idRadio + "1", idRadio + "2", "switch:autosave", idVolume, idChoice, idWrap, idIndent, idFont}

// accents are the showcase's accent seeds (all pass theme.Check).
var accents = []struct {
	name string
	pair theme.Pair
}{
	{"Blue", theme.Pair{}}, // the theme's own
	{"Royal", theme.Pair{Light: theme.Hex("#1f5fd1"), Dark: theme.Hex("#6ea2ff")}}, // the accent before 2026-11-30
	{"Teal", theme.Pair{Light: theme.Hex("#0e7468"), Dark: theme.Hex("#4fd1c0")}},
	{"Violet", theme.Pair{Light: theme.Hex("#6d3fd8"), Dark: theme.Hex("#b69bff")}},
	{"Graphite", theme.Pair{Light: theme.Hex("#3d4450"), Dark: theme.Hex("#c3c9d3")}},
}

var (
	themeNames   = builtinNames()
	densityNames = []string{"Compact", "Regular", "Comfortable"}
	densities    = []theme.Density{theme.Compact, theme.Regular, theme.Comfortable}
	shapeNames   = []string{"Square", "Subtle", "Round"}
	shapes       = []theme.Roundness{theme.Square, theme.Subtle, theme.Round}
	modeNames    = []string{"System", "Light", "Dark"}
)

// State is the page shown and where each is scrolled, the dials, and the
// component demos' state.
type State struct {
	page                   int
	builtin                int // index into theme.Builtin()
	density, shape, accent int // indexes into densities, shapes, accents
	mode                   int // 0 follows the system, 1 light, 2 dark
	theme                  theme.Theme
	dialOpen               string
	dialIndex              int

	// scroll is each page's place: the lines scrolled past, whole in a
	// terminal, any fraction in a window (see scroll.go).
	scroll  [pageCount]float64
	pending string // a section to scroll to once its page is laid out
	dragBar bool   // the scroll bar is held
	rects   map[string]layout.Rect
	points  map[string]layout.PointRect // a window's (nil in a terminal)
	line    float64                     // a window's line height in points (0 in a terminal)

	row, tab, choice, indent int
	wrap, popover            bool
	dropdown                 flatui.Select // the dropdown demo

	// focus is the focused demo control's ID ("": none); the rest is the
	// controls' state. The text inputs are flatui's, edited through Handle
	// (see textInput).
	focus        string
	query, font  flatui.TextField
	notes        flatui.Textarea
	format, trim bool
	matchCase    bool // the toggle buttons
	words        bool
	radio        int
	autosave     bool
	volume       float64
}

// NewState opens on the colors in the default theme.
func NewState() *State {
	s := &State{density: 1, shape: 1, choice: 1, indent: 1, wrap: true, format: true, radio: 2, autosave: true, volume: 0.6}
	s.dropdown.SetOptions(appearanceNames)
	s.font.Value = "Menlo"
	s.notes.SetValue("A commit message:\nthe first line a summary, then the why.")
	s.notes.SetSoftWrap(true)
	s.restyle()
	return s
}

// restyle derives the theme from the dials; View returns it, so every
// host restyles live.
func (s *State) restyle() {
	seeds := theme.Seeds{Density: densities[s.density], Roundness: shapes[s.shape]}
	if s.accent > 0 {
		pair := accents[s.accent].pair
		seeds.Accent = &pair
	}
	s.theme = theme.Builtin()[s.builtin].Theme.With(seeds)
	switch s.mode { // one palette for both appearances pins the look
	case 1:
		s.theme.Dark = s.theme.Light
	case 2:
		s.theme.Light = s.theme.Dark
	}
}

// Handle moves between pages (↑/↓, 1–6, a click), scrolls the page (the
// wheel, the scroll bar, PageUp/PageDown, Home/End), turns the dials (t,
// d, r, a, m, or their menus), works the demo controls and quits (q).
func Handle(s *State, ev flatte.Event, fx flatte.Effects[State]) {
	switch e := ev.(type) {
	case flatte.LayoutEvent:
		s.laidOut(e)
	case flatte.FocusEvent:
		s.dropdown.Handle(idSelect, ev) // the window losing focus closes it
	case flatte.PasteEvent, flatte.ClipboardEvent:
		if in := s.textInput(s.focus); in != nil {
			in.Handle(s.focus, ev, fx)
		}
	case flatte.MenuEvent: // a text input's context menu
		if in := s.textInput(e.Target); in != nil {
			in.Handle(e.Target, ev, fx)
		}
	case flatte.KeyEvent:
		if dialKey(s, e) || controlKey(s, e, fx) || s.scrollKey(e) {
			return
		}
		switch {
		case e.Key == flatte.KeyUp:
			s.page = (s.page + pageCount - 1) % pageCount
		case e.Key == flatte.KeyDown:
			s.page = (s.page + 1) % pageCount
		case e.Key == flatte.KeyCharacter && e.Rune >= '1' && e.Rune < '1'+pageCount:
			s.page = int(e.Rune - '1')
		case e.Key == flatte.KeyCharacter && e.Rune == 'd':
			s.density = (s.density + 1) % len(densities)
			s.restyle()
		case e.Key == flatte.KeyCharacter && e.Rune == 't':
			s.builtin = (s.builtin + 1) % len(themeNames)
			s.restyle()
		case e.Key == flatte.KeyCharacter && e.Rune == 'r':
			s.shape = (s.shape + 1) % len(shapes)
			s.restyle()
		case e.Key == flatte.KeyCharacter && e.Rune == 'a':
			s.accent = (s.accent + 1) % len(accents)
			s.restyle()
		case e.Key == flatte.KeyCharacter && e.Rune == 'm':
			s.mode = (s.mode + 1) % len(modeNames)
			s.restyle()
		case e.Key == flatte.KeyEscape:
			s.dialOpen, s.popover, s.focus = "", false, ""
		case e.Key == flatte.KeyCharacter && e.Rune == 'q', e.Key == flatte.KeyCtrlC:
			fx.Quit()
		}
	case flatte.MouseEvent:
		// The dropdown takes its own clicks, and while open every click
		// (one outside closes it and goes no further) and the wheel.
		if s.dropdown.Handle(idSelect, e) {
			if e.Action == flatte.MousePress && (e.Target == idSelect || strings.HasPrefix(e.Target, idSelect+":")) {
				s.focus = idSelect
			}
			return
		}
		// A window follows a drag on the slider to its release (or Escape,
		// which brings back the old value), whatever the pointer crosses.
		if e.HasValue && e.Target == idVolume {
			s.volume = e.Value
		}
		// A text input takes its clicks and drags; a press also focuses it
		// (click, below).
		if in := s.textInput(e.Target); in != nil && in.Handle(e.Target, e, fx) && e.Action != flatte.MousePress {
			return
		}
		if s.scrollMouse(e) || e.Action != flatte.MousePress || e.Button != flatte.MouseLeft {
			return
		}
		if e.Target == idVolume && !e.HasValue {
			s.volume = layout.Slider{}.ValueAt(e.X-e.TargetRect.X, e.TargetRect.W)
		}
		click(s, e.Target)
	}
}

func dialKey(s *State, e flatte.KeyEvent) bool {
	count := dialCount(s.dialOpen)
	if count == 0 {
		return false
	}
	switch e.Key {
	case flatte.KeyEscape:
		s.dialOpen = ""
	case flatte.KeyUp:
		s.dialIndex = (s.dialIndex + count - 1) % count
	case flatte.KeyDown:
		s.dialIndex = (s.dialIndex + 1) % count
	case flatte.KeyEnter:
		click(s, kit.OptionID(s.dialOpen, s.dialIndex))
	default:
		return false
	}
	return true
}

func dialCount(id string) int {
	switch id {
	case idTheme:
		return len(themeNames)
	case idDensity:
		return len(densities)
	case idShape:
		return len(shapes)
	case idAccent:
		return len(accents)
	case idMode:
		return len(modeNames)
	}
	return 0
}

func dialSelected(s *State, id string) int {
	switch id {
	case idTheme:
		return s.builtin
	case idDensity:
		return s.density
	case idShape:
		return s.shape
	case idAccent:
		return s.accent
	case idMode:
		return s.mode
	}
	return 0
}

// textInput is a live text field or area of the page: flatui's widgets,
// whose Handle is the whole of their editing.
type textInput interface {
	Handle(id string, ev flatte.Event, clip flatui.Clipboard) bool
	EditMenu() []flatte.MenuItem
	SelectedText() string
}

// textInput is the text input laid out with id, nil for none.
func (s *State) textInput(id string) textInput {
	switch id {
	case idQuery:
		return &s.query
	case idFont:
		return &s.font
	case idNotes:
		return &s.notes
	}
	return nil
}

// ContextMenu is a text input's Edit menu (Handle takes the choice).
func ContextMenu(s *State, target string) []flatte.MenuItem {
	if in := s.textInput(target); in != nil {
		return in.EditMenu()
	}
	return nil
}

// controlKey moves focus through the demo controls (Tab, Shift-Tab; the
// page scrolls to show the focused one), gives the focused text input its
// keys, and works the focused control (Space, Enter, ←/→); it reports
// whether it used the key.
func controlKey(s *State, e flatte.KeyEvent, fx flatte.Effects[State]) bool {
	// The dropdown is flatui's: its Handle is the whole of it (Tab closes
	// it and moves on).
	if s.focus == idSelect && s.dropdown.Handle(idSelect, e) {
		return true
	}
	if e.Key == flatte.KeyTab {
		i := slices.Index(controls, s.focus)
		switch {
		case e.Mod&flatte.ModShift != 0 && i <= 0:
			i = len(controls) - 1
		case e.Mod&flatte.ModShift != 0:
			i--
		default:
			i = (i + 1) % len(controls)
		}
		s.focus = controls[i]
		if s.page != pageComponents {
			s.page, s.pending = pageComponents, s.focus
		} else {
			s.reveal(s.focus)
		}
		return true
	}
	if s.focus == "" {
		return false
	}
	if in := s.textInput(s.focus); in != nil {
		// Ctrl+C quits unless there is a selection to copy.
		if e.Key == flatte.KeyCtrlC && in.SelectedText() == "" {
			return false
		}
		if in.Handle(s.focus, e, fx) {
			return true
		}
		if e.Key == flatte.KeyUp || e.Key == flatte.KeyDown {
			return true // a field has no rows: ↑/↓ leave the page where it is
		}
	}
	switch {
	case e.Key == flatte.KeyEnter, e.Key == flatte.KeyCharacter && e.Rune == ' ':
		click(s, s.focus)
	case e.Key == flatte.KeyLeft || e.Key == flatte.KeyRight:
		step := 1
		if e.Key == flatte.KeyLeft {
			step = -1
		}
		switch {
		case s.focus == idVolume:
			s.volume = min(max(s.volume+0.05*float64(step), 0), 1)
		case s.focus == idChoice:
			s.choice = min(max(s.choice+step, 0), 2)
		case s.focus == idIndent:
			s.indent = min(max(s.indent+step, 0), 2)
		case strings.HasPrefix(s.focus, idRadio):
			s.radio = min(max(s.radio+step, 0), 2)
			s.focus = idRadio + strconv.Itoa(s.radio)
		default:
			return false
		}
	default:
		return false
	}
	return true
}

func click(s *State, target string) {
	if s.dialOpen != "" && target != s.dialOpen && !strings.HasPrefix(target, s.dialOpen+":") {
		s.dialOpen = ""
	}
	for _, id := range []string{idTheme, idDensity, idShape, idAccent, idMode} {
		if target == id {
			if s.dialOpen == id {
				s.dialOpen = ""
			} else {
				s.dialOpen, s.dialIndex = id, dialSelected(s, id)
			}
			return
		}
	}
	for i := range pageCount {
		if target == pageID(i) {
			s.page = i
		}
	}
	for _, sec := range sections {
		if target == navPrefix+sec.id {
			s.showSection(sec.id)
		}
	}
	dial := func(id string, n int, set *int) {
		for i := range n {
			if target == kit.OptionID(id, i) {
				s.dialOpen = ""
				s.dialIndex = i
				*set = i
				s.restyle()
			}
		}
	}
	dial(idTheme, len(themeNames), &s.builtin)
	dial(idDensity, len(densities), &s.density)
	dial(idShape, len(shapes), &s.shape)
	dial(idAccent, len(accents), &s.accent)
	dial(idMode, len(modeNames), &s.mode)
	for i := range 3 {
		switch target {
		case kit.OptionID(idChoice, i):
			s.choice, s.focus = i, idChoice
		case kit.OptionID(idIndent, i):
			s.indent, s.focus = i, idIndent
		}
	}
	if slices.Contains(controls, target) {
		s.focus = target
	}
	switch {
	case strings.HasPrefix(target, rowPrefix):
		s.row, _ = strconv.Atoi(target[len(rowPrefix):])
	case strings.HasPrefix(target, tabPrefix):
		s.tab, _ = strconv.Atoi(target[len(tabPrefix):])
	case target == idWrap:
		s.wrap = !s.wrap
	case target == "check:format":
		s.format = !s.format
	case target == "check:trim":
		s.trim = !s.trim
	case target == idCase:
		s.matchCase = !s.matchCase
	case target == idWords:
		s.words = !s.words
	case strings.HasPrefix(target, idRadio):
		s.radio, _ = strconv.Atoi(target[len(idRadio):])
	case target == "switch:autosave":
		s.autosave = !s.autosave
	case target == idOpen:
		s.popover = !s.popover
	}
}

func pageID(i int) string { return fmt.Sprintf("%s%d", pagePrefix, i) }

// Frame geometry, in cells: the sidebar's width and the page's margins.
const (
	sidebarW = 24
	pagePadX = 3
)

// View is the toolbar over the sidebar and the scrolled page, in the theme
// the dials make (Frame.Theme: the host restyles to it).
func View(s *State, ctx flatte.RenderContext) flatte.Frame {
	t := &s.theme
	// The page's width inside its margins and the scroll bar: the specimen
	// grids fill it.
	w := max(ctx.Width-sidebarW-1-1-2*pagePadX, 20)
	var page layout.Node
	switch s.page {
	case pageType:
		page = typePage(t)
	case pageShape:
		page = shapePage(t, w, ctx.Graphical)
	case pageIcons:
		page = iconsPage(w)
	case pageComponents:
		page = componentsPage(s, w)
	case pageShell:
		page = shellPage(s)
	default:
		page = colorsPage(t, ctx.Graphical)
	}
	root := layout.Col{
		NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1)},
		Children: []layout.Node{
			toolbar(s),
			divider(false),
			layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1)}, Children: []layout.Node{
				sidebar(s),
				divider(true),
				s.scrolled(page),
			}},
		},
	}
	return flatte.Frame{Title: "Flatte design system", Theme: t, Root: root}
}

// divider is a hairline between panes, vertical or horizontal.
func divider(vertical bool) layout.Node {
	nb := layout.NodeBase{W: layout.Grow(1), H: layout.Points(1), Box: layout.Box{Fill: layout.FillSeparator}}
	if vertical {
		nb.W, nb.H = layout.Points(1), layout.Grow(1)
	}
	return layout.Col{NodeBase: nb}
}

// sidebar is the site's navigation: the foundations' pages, the
// Components page's sections (the one at the top of the page selected),
// and the patterns.
func sidebar(s *State) layout.Node {
	row := func(id string, icon layout.IconName, title string, selected bool) layout.Node {
		return kit.ListRow{ID: id, Icon: icon, Title: title, Selected: selected, Active: true}.Layout()
	}
	var foundations, components []layout.Node
	for i := pageColors; i <= pageIcons; i++ {
		foundations = append(foundations, row(pageID(i), pageGlyphs[i], pageNames[i], s.page == i))
	}
	current := s.currentSection()
	for i, sec := range sections {
		components = append(components, row(navPrefix+sec.id, sec.icon, sec.title, i == current))
	}
	patterns := []layout.Node{row(pageID(pageShell), pageGlyphs[pageShell], pageNames[pageShell], s.page == pageShell)}
	group := func(title string, rows []layout.Node) layout.Node {
		return kit.Section{Title: title, Children: []layout.Node{layout.Col{Children: rows}}}.Layout()
	}
	return layout.Col{NodeBase: layout.NodeBase{ID: idSidebar, W: layout.Fixed(sidebarW), H: layout.Grow(1), Gap: 1, PadLeft: 1, PadRight: 1, Box: layout.Box{Fill: layout.FillChrome}}, Children: []layout.Node{
		group("Foundations", foundations), group("Components", components), group("Patterns", patterns),
	}}
}

// toolbar is the site's name and the dials — theme, density, shape,
// accent, appearance — each a labelled menu: the whole showcase restyles as
// they turn.
func toolbar(s *State) layout.Node {
	// Each dial is held to its menu button's width (the chosen name and
	// the button's ends), so it is always a menu, never a row of choices.
	dial := func(name, id string, options []string, selected int) layout.Node {
		return layout.Row{NodeBase: layout.NodeBase{Gap: 1}, Align: layout.AlignCenter, Children: []layout.Node{
			layout.Label{Text: name, Style: layout.TextStyle{Role: layout.TextMeta}},
			layout.Row{NodeBase: layout.NodeBase{W: layout.Fixed(len([]rune(options[selected])) + 6)}, Children: []layout.Node{
				kit.Segmented{ID: id, Options: options, Selected: selected, Focused: s.focus == id, Tooltip: name, Open: s.dialOpen == id, Highlighted: s.dialIndex}.Layout(),
			}},
		}}
	}
	names := make([]string, len(accents))
	for i, a := range accents {
		names[i] = a.name
	}
	return layout.Row{
		NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.BarSize(), Gap: 3, PadLeft: 2, PadRight: 2, Box: layout.Box{Fill: layout.FillChrome}},
		Align:    layout.AlignCenter,
		Children: []layout.Node{
			layout.Label{Text: "Flatte", Style: layout.TextStyle{Role: layout.TextStrong}},
			layout.Row{NodeBase: layout.NodeBase{Gap: 2}, Align: layout.AlignCenter, Children: []layout.Node{
				dial("Theme", idTheme, themeNames, s.builtin),
				dial("Density", idDensity, densityNames, s.density),
				dial("Shape", idShape, shapeNames, s.shape),
				dial("Accent", idAccent, names, s.accent),
				dial("Mode", idMode, modeNames, s.mode),
			}},
		},
	}
}

// builtinNames are the built-in themes' names, capitalized for the dial.
func builtinNames() []string {
	var out []string
	for _, n := range theme.Builtin() {
		out = append(out, strings.ToUpper(n.Name[:1])+n.Name[1:])
	}
	return out
}

func main() {
	gui := runtime.GOOS == "js" // a browser page always draws on the canvas
	if window.Supported() && !gui {
		flag.BoolVar(&gui, "gui", false, "run in a native window instead of the terminal")
	}
	flag.Parse()
	app := flatte.App[State]{State: NewState(), Handle: Handle, View: View, ContextMenu: ContextMenu}
	opts := []flatte.Option{flatte.WithTheme(theme.Default()), flatte.WithMouse(flatte.MouseModeCellMotion), flatte.WithoutDefaultQuit(), flatte.WithPreciseScrolling()}
	if gui {
		opts = append(opts, window.Options{Title: "Flatte design system", Width: 120, Height: 40})
	}
	if err := flatte.Run(context.Background(), app, opts...); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
