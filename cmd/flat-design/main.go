// Command flat-design is Flatte's design system shown by Flatte itself: the
// palettes, the type scale, the spacing, size, radius and stroke scales,
// the icons, every flatui/kit component and control in its states, and an
// app shell, restyled live by the toolbar's theme, density, shape, accent
// and appearance dials, in a terminal (themed cells), with -gui in a native
// window (-text 18 sets its text larger, and the rows that hold it), and
// compiled to WebAssembly on a browser canvas.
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
	idTabs     = "tabs"
	idChoice   = "choice"
	idIndent   = "indent"
	idWrap     = "wrap"
	idEdge     = "selection-edge"
	idOpen     = "open"
	idPopover  = idOpen + ":menu" // flatui.Popup's: its nodes are the trigger's
	idQuery    = "query"
	idNotes    = "notes"
	idFont     = "font"
	idRadio    = "radio"
	idFormat   = "check:format"
	idTrim     = "check:trim"
	idAutosave = "switch:autosave"
	idVolume   = "volume"
	idCase     = "toggle:case"
	idWords    = "toggle:words"
	idSelect   = "appearance"
	idFiles    = "files"
)

// appearanceNames are the dropdown demo's choices.
var appearanceNames = []string{"System", "Light", "Dark"}

// controls are the focusable demo controls, in Tab order (the page's).
var controls = []string{"primary", "secondary", "quiet", "danger", "icon", idCase, idWords, idQuery, idNotes, idSelect, idFormat, idTrim,
	idRadio, idAutosave, idVolume, idChoice, idWrap, idIndent, idFont, idEdge}

// The toolbar's dials, each a flatui.Select laid out as a pop-up button.
const (
	dialTheme = iota
	dialDensity
	dialShape
	dialAccent
	dialMode
	dialCount
)

var (
	dialIDs   = [dialCount]string{idTheme, idDensity, idShape, idAccent, idMode}
	dialNames = [dialCount]string{"Theme", "Density", "Shape", "Accent", "Mode"}
)

// accents are the showcase's accent seeds (all pass theme.Check).
var accents = []struct {
	name string
	pair theme.Pair
}{
	{"Default", theme.Pair{}}, // the theme's own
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
	page int
	// dials are the toolbar's: the theme (an index into theme.Builtin()),
	// density, shape and accent (into densities, shapes, accents) and the
	// appearance (0 follows the system, 1 light, 2 dark).
	dials         [dialCount]flatui.Select
	theme         theme.Theme
	text          float64 // the interface text's size in a window (0: the theme's)
	selectionEdge flatui.Toggle

	// scroll is each page's place: the lines scrolled past, whole in a
	// terminal, any fraction in a window (see scroll.go).
	scroll  [pageCount]float64
	pending string // a section to scroll to once its page is laid out
	dragBar bool   // the scroll bar is held
	rects   map[string]layout.Rect
	points  map[string]layout.PointRect // a window's (nil in a terminal)
	line    float64                     // a window's line height in points (0 in a terminal)

	row      int
	tabDocs  []kit.Tab       // the live tab strip's tabs, in their order
	tabs     flatui.TabStrip // and its state (a drag moves tabDocs)
	choice   flatui.Select   // the segmented controls (inline)
	indent   flatui.Select
	wrap     flatui.Toggle
	popover  flatui.Popup
	dropdown flatui.Select // the dropdown demo

	// focus is the focused demo control's ID ("": none), byKey whether the
	// keyboard put it there (Tab): only then does a control show its ring,
	// as on a Mac (a text input always does). The rest is the controls'
	// state, each flatui's, worked through its Handle (see control).
	focus            string
	byKey            bool
	query, font      flatui.TextField
	notes            flatui.Textarea
	format, trim     flatui.Toggle
	matchCase, words flatui.Toggle // the toggle buttons
	radio            flatui.Select // inline: a radio group
	autosave         flatui.Toggle
	volume           flatui.Slider
}

// dial is dial k's choice.
func (s *State) dial(k int) int { return s.dials[k].Selected() }

// NewState opens on the colors in the default theme.
func NewState() *State {
	s := newDials(0, 1, 1, 0)
	s.choice.SetOptions([]string{"Tabs", "2 spaces", "4 spaces"})
	s.indent.SetOptions([]string{"Tabs", "2 spaces", "4 spaces"})
	s.radio.SetOptions([]string{"Light", "Dark", "System"})
	for _, sel := range []*flatui.Select{&s.choice, &s.indent, &s.radio} {
		sel.SetInline(true)
	}
	s.choice.Select(1)
	s.indent.Select(1)
	s.radio.Select(2)
	s.wrap.Checked, s.format.Checked, s.autosave.Checked = true, true, true
	s.volume.Value = 0.6
	s.tabDocs = []kit.Tab{{ID: tabPrefix + "0", Label: "main.go"}, {ID: tabPrefix + "1", Label: "theme.go", Modified: true}, {ID: tabPrefix + "2", Label: "kit.go"}}
	s.tabs.SetTabs(s.tabDocs)
	s.dropdown.SetOptions(appearanceNames)
	s.font.Value = "Menlo"
	s.notes.SetValue("A commit message:\nthe first line a summary, then the why.")
	s.notes.SetSoftWrap(true)
	s.restyle()
	return s
}

// newDials is a state whose dials are set (the appearance follows the
// system), its theme not yet derived (restyle).
func newDials(builtin, density, shape, accent int) *State {
	s := &State{selectionEdge: flatui.Toggle{Checked: true}}
	names := make([]string, len(accents))
	for i, a := range accents {
		names[i] = a.name
	}
	options := [dialCount][]string{themeNames, densityNames, shapeNames, names, modeNames}
	for k, at := range [dialCount]int{builtin, density, shape, accent, 0} {
		s.dials[k].SetOptions(options[k])
		s.dials[k].Select(at)
	}
	return s
}

// restyle derives the theme from the dials; View returns it, so every
// host restyles live.
func (s *State) restyle() {
	seeds := theme.Seeds{Density: densities[s.dial(dialDensity)], Roundness: shapes[s.dial(dialShape)]}
	if a := s.dial(dialAccent); a > 0 {
		pair := accents[a].pair
		seeds.Accent = &pair
	}
	s.theme = theme.Builtin()[s.dial(dialTheme)].Theme.With(seeds)
	s.theme.HideSelectionEdge = !s.selectionEdge.Checked
	if ts := &s.theme.Type; s.text > 0 { // every role but code's, in proportion
		k := s.text / ts.Body.Size
		for _, spec := range []*theme.TextSpec{&ts.PageTitle, &ts.Title, &ts.Body, &ts.Meta, &ts.Caption} {
			spec.Size, spec.Line = spec.Size*k, spec.Line*k
		}
	}
	switch s.dial(dialMode) { // one palette for both appearances pins the look
	case 1:
		s.theme.Dark = s.theme.Light
	case 2:
		s.theme.Light = s.theme.Dark
	}
}

// Handle moves between pages (↑/↓, 1–6, a click), scrolls the page (the
// wheel, the scroll bar, PageUp/PageDown, Home/End), turns the dials (t,
// d, r, a, m, or their menus), works the demo controls and quits (q).
// Each control is flatui's: an open menu or popover takes every event
// first, then the control under the pointer or with focus gets its
// events through its Handle, and what it uses goes no further.
func Handle(s *State, ev flatte.Event, fx flatte.Effects[State]) {
	switch e := ev.(type) {
	case flatte.LayoutEvent:
		s.laidOut(e)
		for _, id := range popups() {
			if sel, ok := s.control(id).(*flatui.Select); ok && sel.IsOpen() {
				sel.Handle(id, e)
			}
		}
	case flatte.FocusEvent:
		for _, id := range popups() { // the window losing focus closes them
			s.control(id).Handle(id, ev)
		}
	case flatte.PasteEvent, flatte.ClipboardEvent:
		if in := s.textInput(s.focus); in != nil {
			in.Handle(s.focus, ev, fx)
		}
	case flatte.MenuEvent: // a text input's context menu
		if in := s.textInput(e.Target); in != nil {
			in.Handle(e.Target, ev, fx)
		}
	case flatte.KeyEvent:
		if s.openHandle(e) || e.Mod != 0 && s.tabKey(e) || controlKey(s, e, fx) || s.scrollKey(e) {
			return
		}
		cycle := map[rune]int{'t': dialTheme, 'd': dialDensity, 'r': dialShape, 'a': dialAccent, 'm': dialMode}
		k, isDial := cycle[e.Rune]
		switch {
		case e.Key == flatte.KeyUp:
			s.setPage((s.page + pageCount - 1) % pageCount)
		case e.Key == flatte.KeyDown:
			s.setPage((s.page + 1) % pageCount)
		case e.Key == flatte.KeyCharacter && e.Rune >= '1' && e.Rune < '1'+pageCount:
			s.setPage(int(e.Rune - '1'))
		case e.Key == flatte.KeyCharacter && isDial:
			s.dials[k].Select((s.dial(k) + 1) % len(s.dials[k].Options()))
			s.restyle()
		case e.Key == flatte.KeyEscape:
			s.focus, s.byKey = "", false
		case e.Key == flatte.KeyCharacter && e.Rune == 'q', e.Key == flatte.KeyCtrlC:
			fx.Quit()
		}
	case flatte.MouseEvent:
		capturedPopup := ""
		for _, id := range popups() {
			c := s.control(id)
			if captured, ok := c.(interface{ Captures(flatte.MouseEvent) bool }); ok && captured.Captures(e) {
				capturedPopup = id
				if c.Handle(id, e) {
					s.used(id)
					return
				}
				break
			}
		}
		// A press focuses the control under it, the pointer's focus: no ring.
		owner := s.owner(e.Target)
		if owner == capturedPopup {
			owner = "" // it had its event; an unhandled popup row falls through
		}
		if e.Action == flatte.MousePress && e.Button == flatte.MouseLeft && slices.Contains(controls, owner) {
			s.focus, s.byKey = owner, false
		}
		if c := s.control(owner); c != nil && c.Handle(owner, e) {
			s.used(owner)
			return
		}
		// A text input takes its clicks and drags; a press also focuses it
		// (above).
		if in := s.textInput(e.Target); in != nil && in.Handle(e.Target, e, fx) {
			return
		}
		if change, used := s.tabs.Handle(e); used {
			s.applyTab(change)
			return
		}
		if s.scrollMouse(e) || e.Action != flatte.MousePress || e.Button != flatte.MouseLeft {
			return
		}
		click(s, e.Target)
	}
}

// control is the flatui control laid out with id, nil for none (a button,
// a text input).
func (s *State) control(id string) interface {
	Handle(id string, ev flatte.Event) bool
} {
	for k, d := range dialIDs {
		if id == d {
			return &s.dials[k]
		}
	}
	switch id {
	case idSelect:
		return &s.dropdown
	case idOpen:
		return &s.popover
	case idChoice:
		return &s.choice
	case idIndent:
		return &s.indent
	case idRadio:
		return &s.radio
	case idVolume:
		return &s.volume
	case idEdge:
		return &s.selectionEdge
	case idWrap:
		return &s.wrap
	case idFormat:
		return &s.format
	case idTrim:
		return &s.trim
	case idAutosave:
		return &s.autosave
	case idCase:
		return &s.matchCase
	case idWords:
		return &s.words
	}
	return nil
}

// popups are the controls that open over the page.
func popups() []string {
	return append(dialIDs[:], idSelect, idOpen, idChoice, idIndent)
}

// owner is the control a node belongs to: the control's own ID, or one its
// parts' IDs ("id:…") start with; "" for none.
func (s *State) owner(target string) string {
	for _, id := range append(popups(), controls...) {
		if target == id || strings.HasPrefix(target, id+":") {
			return id
		}
	}
	return ""
}

// openHandle gives the open menu or popover first use of a key.
func (s *State) openHandle(ev flatte.KeyEvent) bool {
	for _, id := range popups() {
		c := s.control(id)
		if o, ok := c.(interface{ IsOpen() bool }); ok && o.IsOpen() {
			used := c.Handle(id, ev)
			s.used(id)
			if id == idOpen && !used {
				// The popover has the keyboard, as an open menu does: Tab
				// closes it and moves on, and only Ctrl+C passes under it.
				if ev.Key == flatte.KeyTab {
					s.popover.Close()
					return false
				}
				return ev.Key != flatte.KeyCtrlC
			}
			return used
		}
	}
	return false
}

// tabKey gives the tab strip the app-wide tab keys (⇧⌘[ ], ⌃⇥).
func (s *State) tabKey(e flatte.KeyEvent) bool {
	_, used := s.tabs.Handle(e)
	return used
}

// applyTab moves a dragged tab in tabDocs (the strip has no close actions).
func (s *State) applyTab(c flatui.TabChange) {
	if c.Kind == flatui.TabMove {
		tab := s.tabDocs[c.Index]
		s.tabDocs = slices.Insert(slices.Delete(s.tabDocs, c.Index, c.Index+1), c.To, tab)
		s.tabs.SetTabs(s.tabDocs)
	}
}

// used follows up a control's change: a dial restyles the showcase.
func (s *State) used(id string) {
	if id == idEdge || slices.Contains(dialIDs[:], id) {
		s.restyle()
	}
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
// page scrolls to show the focused one, which shows its ring), gives the
// focused control its keys (its Handle: a text input's editing, a
// select's, a toggle's Space, a slider's arrows) and presses a focused
// button (Space, Enter); it reports whether it used the key.
func controlKey(s *State, e flatte.KeyEvent, fx flatte.Effects[State]) bool {
	// A focused control's Handle comes first (an open dropdown closes on
	// Tab and leaves Tab to move on).
	if c := s.control(s.focus); c != nil && s.focus != "" && c.Handle(s.focus, e) {
		s.used(s.focus)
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
		s.focus, s.byKey = controls[i], true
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
		return false
	}
	if s.control(s.focus) == nil && (e.Key == flatte.KeyEnter || e.Key == flatte.KeyCharacter && e.Rune == ' ') {
		click(s, s.focus) // a button
		return true
	}
	return false
}

func click(s *State, target string) {
	for i := range pageCount {
		if target == pageID(i) {
			s.setPage(i)
		}
	}
	for _, sec := range sections {
		if target == navPrefix+sec.id {
			s.showSection(sec.id)
		}
	}
	if slices.Contains(controls, target) {
		s.focus, s.byKey = target, false
	}
	switch {
	case strings.HasPrefix(target, rowPrefix):
		s.row, _ = strconv.Atoi(target[len(rowPrefix):])
	}
}

// setPage clears component focus and closes open popups when the page
// containing those controls is left, so input cannot keep going to a
// hidden control.
func (s *State) setPage(page int) {
	if s.page == page {
		return
	}
	s.page = page
	s.focus, s.byKey = "", false
	for _, id := range popups() {
		s.control(id).(interface{ Close() }).Close()
	}
}

// ring reports whether control id shows its focus ring: it has focus, and
// the keyboard put it there or it takes text.
func (s *State) ring(id string) bool {
	return s.focus == id && (s.byKey || s.textInput(id) != nil)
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
		page = shellPage(s, w)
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
	dials := make([]layout.Node, dialCount)
	for k, id := range dialIDs {
		d := s.dials[k]
		dials[k] = layout.Row{NodeBase: layout.NodeBase{Gap: 1}, Align: layout.AlignCenter, Children: []layout.Node{
			layout.Label{Text: dialNames[k], Style: layout.TextStyle{Role: layout.TextMeta}},
			layout.Row{NodeBase: layout.NodeBase{W: layout.Fixed(len([]rune(d.Value())) + 6)}, Children: []layout.Node{
				d.LayoutSegmented(kit.Segmented{ID: id, Tooltip: dialNames[k]}),
			}},
		}}
	}
	return layout.Row{
		NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.BarSize(), Gap: 3, PadLeft: 2, PadRight: 2, Box: layout.Box{Fill: layout.FillChrome}},
		Align:    layout.AlignCenter,
		Children: []layout.Node{
			layout.Label{Text: "Flatte", Style: layout.TextStyle{Role: layout.TextStrong}},
			layout.Row{NodeBase: layout.NodeBase{Gap: 2}, Align: layout.AlignCenter, Children: dials},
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
	edge := flag.Bool("selection-edge", true, "show a leading edge on selected rows")
	text := flag.Float64("text", 0, "a window's interface text size in points (0: the theme's)")
	flag.Parse()
	s := NewState()
	s.text = *text
	s.selectionEdge.Checked = *edge
	s.restyle()
	app := flatte.App[State]{State: s, Handle: Handle, View: View, ContextMenu: ContextMenu}
	opts := []flatte.Option{flatte.WithTheme(theme.Default()), flatte.WithMouse(flatte.MouseModeCellMotion), flatte.WithoutDefaultQuit(), flatte.WithPreciseScrolling()}
	if gui {
		opts = append(opts, window.Options{Title: "Flatte design system", Width: 120, Height: 40})
	}
	if err := flatte.Run(context.Background(), app, opts...); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
