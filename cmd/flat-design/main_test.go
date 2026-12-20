package main

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatest"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/theme"
)

func app() flatte.App[State] {
	return flatte.App[State]{State: NewState(), Handle: Handle, View: View, ContextMenu: ContextMenu}
}

// start runs the gallery in a themed terminal of w×h cells.
func start(t *testing.T, w, h int) *flatest.Driver[State] {
	t.Helper()
	th := theme.Default()
	d := flatest.StartWith(app(), flatest.Options{Width: w, Height: h, Theme: &th})
	t.Cleanup(d.Close)
	return d
}

// golden compares the frame with testdata/<name>.golden (ANSI stripped);
// goldens are edited by hand when a view change is intended.
func golden(t *testing.T, d *flatest.Driver[State], name string) {
	t.Helper()
	got := flatest.CleanFrame(d.Frame().Content)
	path := filepath.Join("testdata", name+".golden")
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (frame was:\n%s)", err, got)
	}
	if got != string(want) {
		t.Fatalf("%s differs:\n got:\n%s\nwant:\n%s", name, got, want)
	}
}

func key(d *flatest.Driver[State], k flatte.Key) { d.Send(flatte.KeyEvent{Key: k}) }

func char(d *flatest.Driver[State], r rune) {
	d.Send(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: r})
}

// wheel turns the wheel one notch over the page.
func wheel(d *flatest.Driver[State], b flatte.MouseButton) {
	v := d.State().rects[idView]
	d.Send(flatte.MouseEvent{X: v.X + v.W/2, Y: v.Y + v.H/2, Button: b, Action: flatte.MousePress})
}

func TestPagesInATerminal(t *testing.T) {
	d := start(t, 120, 40)
	for i, name := range []string{"colors", "type", "shape", "icons", "components", "shell"} {
		if d.State().page != i {
			t.Fatalf("page %d, want %d (%s)", d.State().page, i, name)
		}
		golden(t, d, name)
		key(d, flatte.KeyDown)
	}
	if d.State().page != pageColors {
		t.Fatalf("page %d after wrapping", d.State().page)
	}
	char(d, '5')
	if d.State().page != pageComponents {
		t.Fatalf("5 showed page %d", d.State().page)
	}
}

// Every page scrolls: the wheel by three rows, PageDown/PageUp by a view,
// End and Home to its ends, never past them; the scroll bar follows. A
// page that fits does not move.
func TestEveryPageScrolls(t *testing.T) {
	d := start(t, 120, 24)
	for p := range pageCount {
		char(d, rune('1'+p))
		s := d.State()
		end := s.end()
		if end == 0 {
			wheel(d, flatte.MouseWheelDown)
			if s.scroll[p] != 0 {
				t.Errorf("%s fits but scrolled to %v", pageNames[p], s.scroll[p])
			}
			continue
		}
		wheel(d, flatte.MouseWheelDown)
		if want := min(float64(wheelLines), end); s.scroll[p] != want {
			t.Errorf("%s: a notch scrolled to %v, want %v", pageNames[p], s.scroll[p], want)
		}
		key(d, flatte.KeyEnd)
		if s.scroll[p] != end {
			t.Errorf("%s: End at %v, want %v", pageNames[p], s.scroll[p], end)
		}
		bar := s.scrollBar()
		if bar.Offset+bar.Visible != bar.Total {
			t.Errorf("%s: the bar at the end shows %d+%d of %d", pageNames[p], bar.Offset, bar.Visible, bar.Total)
		}
		key(d, flatte.KeyPageDown)
		wheel(d, flatte.MouseWheelDown)
		if s.scroll[p] != end {
			t.Errorf("%s: scrolled past the end to %v", pageNames[p], s.scroll[p])
		}
		key(d, flatte.KeyPageUp)
		if want := max(end-float64(s.rects[idView].H-2), 0); s.scroll[p] != want {
			t.Errorf("%s: PageUp at %v, want %v", pageNames[p], s.scroll[p], want)
		}
		key(d, flatte.KeyHome)
		wheel(d, flatte.MouseWheelUp)
		if s.scroll[p] != 0 {
			t.Errorf("%s: Home at %v", pageNames[p], s.scroll[p])
		}
	}
	// The Components and Colors pages are taller than any window.
	for _, p := range []int{pageColors, pageComponents} {
		char(d, rune('1'+p))
		if d.State().end() == 0 {
			t.Errorf("%s does not scroll in a 24-row terminal", pageNames[p])
		}
	}
}

// A scrolled page shows the rows below its first view, and keeps its own
// place when another page is shown and it comes back.
func TestScrolledComponents(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5')
	for range 6 {
		wheel(d, flatte.MouseWheelDown)
	}
	golden(t, d, "components-scrolled")
	char(d, '1')
	if d.State().scroll[pageColors] != 0 {
		t.Fatal("the colors page took the components page's place")
	}
	char(d, '5')
	if d.State().scroll[pageComponents] != 18 {
		t.Fatalf("the components page came back at %v, not 18", d.State().scroll[pageComponents])
	}
}

// The wheel over the sidebar or the toolbar leaves the page where it is.
func TestWheelOutsideThePage(t *testing.T) {
	d := start(t, 120, 30)
	char(d, '5')
	for _, id := range []string{idSidebar, idTheme} {
		r := d.State().rects[id]
		d.Send(flatte.MouseEvent{X: r.X + 1, Y: r.Y, Button: flatte.MouseWheelDown, Action: flatte.MousePress})
	}
	if at := d.State().scroll[pageComponents]; at != 0 {
		t.Fatalf("the wheel outside the page scrolled it to %v", at)
	}
}

// A press on the scroll bar jumps there; a drag moves the page with it
// until the button is let go.
func TestScrollBarPressAndDrag(t *testing.T) {
	d := start(t, 120, 30)
	char(d, '5')
	s := d.State()
	bar := s.rects[idBar]
	at := func(y int, action flatte.MouseAction) {
		d.Send(flatte.MouseEvent{X: bar.X, Y: bar.Y + y, Button: flatte.MouseLeft, Action: action})
	}
	at(bar.H-1, flatte.MousePress)
	if s.scroll[pageComponents] != s.end() {
		t.Fatalf("a press at the bar's foot scrolled to %v, not the end %v", s.scroll[pageComponents], s.end())
	}
	at(bar.H/2, flatte.MouseMotion)
	mid := s.scroll[pageComponents]
	if mid <= 0 || mid >= s.end() {
		t.Fatalf("dragging to the middle scrolled to %v of %v", mid, s.end())
	}
	at(0, flatte.MouseMotion)
	if s.scroll[pageComponents] != 0 {
		t.Fatalf("dragging to the top scrolled to %v", s.scroll[pageComponents])
	}
	d.Send(flatte.MouseEvent{X: bar.X, Y: bar.Y, Action: flatte.MouseRelease})
	d.Send(flatte.MouseEvent{X: bar.X, Y: bar.Y + bar.H - 1, Action: flatte.MouseMotion})
	if s.scroll[pageComponents] != 0 || s.dragBar {
		t.Fatal("the page followed the pointer after the bar was let go")
	}
}

// Tab walks every control, from any page, and the page scrolls to show
// each one whole.
func TestTabRevealsTheFocusedControl(t *testing.T) {
	d := start(t, 120, 30)
	for i, id := range controls {
		key(d, flatte.KeyTab)
		s := d.State()
		if s.focus != id || s.page != pageComponents {
			t.Fatalf("Tab %d: focus %q on page %d, want %q", i+1, s.focus, s.page, id)
		}
		r, v := s.rects[s.frame(id)], s.rects[idView]
		if r.Y < v.Y || r.Y+r.H > v.Y+v.H {
			t.Errorf("focused %s at rows %d–%d, out of the view %d–%d", id, r.Y, r.Y+r.H, v.Y, v.Y+v.H)
		}
	}
	key(d, flatte.KeyTab) // wraps to the first, back up the page
	s := d.State()
	if r, v := s.rects[controls[0]], s.rects[idView]; s.focus != controls[0] || r.Y < v.Y || r.Y+r.H > v.Y+v.H {
		t.Fatalf("Tab wrapped to %q at rows %d–%d of the view %d–%d", s.focus, r.Y, r.Y+r.H, v.Y, v.Y+v.H)
	}
}

// The sidebar lists the Components page's sections: a click scrolls the
// page to one, from any page, and the section at the top is selected.
func TestSidebarSectionLinks(t *testing.T) {
	d := start(t, 120, 30)
	selected := func() string {
		i := d.State().currentSection()
		if i < 0 {
			return ""
		}
		return sections[i].id
	}
	for _, sec := range []string{"sec:structure", "sec:inputs", "sec:actions", "sec:feedback"} {
		press(t, d, navPrefix+sec)
		s := d.State()
		if s.page != pageComponents {
			t.Fatalf("%s showed page %d", sec, s.page)
		}
		start, _, _ := s.span(sec)
		if s.scroll[pageComponents] != min(start, s.end()) {
			t.Errorf("%s: scrolled to %v, the section starts at %v", sec, s.scroll[pageComponents], start)
		}
		if got := selected(); got != sec {
			t.Errorf("after %s the sidebar selects %s", sec, got)
		}
		char(d, '1') // away and back by link
	}
}

func TestClickAPage(t *testing.T) {
	d := start(t, 120, 40)
	press(t, d, pageID(pageType))
	if d.State().page != pageType {
		t.Fatalf("clicking Type showed page %d", d.State().page)
	}
}

func TestThemedCellsPaintTheSurfaces(t *testing.T) {
	th := theme.Default()
	layout.UseCellTheme(&th.Dark)
	t.Cleanup(func() { layout.UseCellTheme(nil) })
	d := start(t, 120, 40)
	frame := d.Frame().Content
	sgr := func(c color.NRGBA) string { return fmt.Sprintf("48;2;%d;%d;%d", c.R, c.G, c.B) }
	for name, c := range map[string]color.NRGBA{"chrome": th.Dark.Chrome, "content": th.Dark.Content, "selection": th.Dark.SelectionActive} {
		if !strings.Contains(frame, sgr(c)) {
			t.Errorf("no %s background in the themed frame", name)
		}
	}
	if !strings.Contains(flatest.CleanFrame(frame), "FOUNDATIONS") {
		t.Error("the caption is not upper case")
	}
}

func TestQuit(t *testing.T) {
	d := flatest.Start(app(), 120)
	t.Cleanup(d.Close)
	char(d, 'q')
	if !d.Quit() {
		t.Fatal("q did not quit")
	}
}

// The dials restyle the whole frame: the frame carries the theme they
// make, and the terminal's cells repaint in it.
func TestDialsRestyleLive(t *testing.T) {
	th := theme.Default()
	d := start(t, 120, 40)
	if got := d.State().theme; got.Size != th.Size || got.Dark.Accent != th.Dark.Accent {
		t.Fatal("the dials do not start at the default theme")
	}
	press(t, d, idDensity)
	if !d.State().dials[dialDensity].IsOpen() {
		t.Fatal("density popup did not open")
	}
	press(t, d, kit.OptionID(idDensity, 0))
	char(d, 'r') // subtle → round
	char(d, 'a') // default → royal
	s := d.State()
	want := theme.Default().With(theme.Seeds{Density: theme.Compact, Roundness: theme.Round, Accent: &accents[1].pair})
	if s.dial(dialDensity) != 0 || s.dial(dialShape) != 2 || s.dial(dialAccent) != 1 || s.theme.Size != want.Size || s.theme.Radius != want.Radius || s.theme.Dark.Accent != want.Dark.Accent {
		t.Fatalf("dials %d/%d/%d, sizes %+v", s.dial(dialDensity), s.dial(dialShape), s.dial(dialAccent), s.theme.Size)
	}
	c := s.theme.Dark.SelectionActive
	if frame := d.Frame().Content; !strings.Contains(frame, fmt.Sprintf("48;2;%d;%d;%d", c.R, c.G, c.B)) {
		t.Error("cells not repainted in the new selection")
	}
	for range accents {
		char(d, 'a')
	}
	if d.State().dial(dialAccent) != 1 {
		t.Fatal("the accent dial does not cycle")
	}
}

func TestDialPopupKeyboard(t *testing.T) {
	d := start(t, 120, 40)
	press(t, d, idDensity)
	key(d, flatte.KeyEscape)
	if d.State().dials[dialDensity].IsOpen() || d.State().dial(dialDensity) != 1 {
		t.Fatal("Escape did not close the popup without changing density")
	}
	press(t, d, idDensity)
	key(d, flatte.KeyDown)
	key(d, flatte.KeyEnter)
	if d.State().dials[dialDensity].IsOpen() || d.State().dial(dialDensity) != 2 {
		t.Fatalf("keyboard choice: open %v, density %d", d.State().dials[dialDensity].IsOpen(), d.State().dial(dialDensity))
	}
}

// Every showcase theme passes the contrast floors.
func TestShowcaseThemesPassCheck(t *testing.T) {
	for i := range accents {
		for j := range densities {
			s := newDials(0, j, 1, i)
			s.restyle()
			if p := s.theme.Check(); len(p) > 0 {
				t.Errorf("%s/%s: %v", accents[i].name, densityNames[j], p)
			}
		}
	}
	// Each built-in theme in its own accent. (The accent dial's blues and
	// teal are cut for Flatte's surfaces; With reports, not corrects, an
	// app accent, so they are checked on Flatte's own only.)
	for i := range themeNames {
		s := newDials(i, 1, 1, 0)
		s.restyle()
		if p := s.theme.Check(); len(p) > 0 {
			t.Errorf("%s: %v", themeNames[i], p)
		}
	}
}

// The theme dial swaps the whole palette, the seeds riding on top, from
// its popup or with t.
func TestThemeDial(t *testing.T) {
	d := start(t, 120, 40)
	if themeNames[0] != "Flatte" || len(themeNames) != len(theme.Builtin()) {
		t.Fatalf("theme dial: %v", themeNames)
	}
	press(t, d, idTheme)
	press(t, d, kit.OptionID(idTheme, 2))
	gruvbox, _ := theme.ByName("gruvbox")
	s := d.State()
	if s.dial(dialTheme) != 2 || s.theme.Dark.Content != gruvbox.Dark.Content || s.theme.Size != gruvbox.Size {
		t.Fatalf("theme %d not applied", s.dial(dialTheme))
	}
	c := s.theme.Dark.Chrome
	if frame := d.Frame().Content; !strings.Contains(frame, fmt.Sprintf("48;2;%d;%d;%d", c.R, c.G, c.B)) {
		t.Error("cells not repainted in gruvbox's chrome")
	}
	char(d, 'd') // a seed rides on the theme
	if s := d.State(); s.theme.Dark.Content != gruvbox.Dark.Content || s.theme.Size == gruvbox.Size {
		t.Error("density did not apply over the theme")
	}
	for range themeNames {
		char(d, 't')
	}
	if d.State().dial(dialTheme) != 2 {
		t.Fatal("the theme dial does not cycle")
	}
}

// The shell's rows sit inside their panes' padding (the pane's recipe): a
// selected row's rounded highlight has a step from the pane's edges.
func TestShellRowsInsideTheirPanes(t *testing.T) {
	s := NewState()
	s.page = pageShell
	m := layout.Metrics{Column: 7.03, Line: 17, Step: 8, Border: 1, DefaultPadding: true}
	sc := layout.LayoutScene(View(s, flatte.RenderContext{Width: 120, Height: 44, Graphical: true}).Root, 120*m.Column, 44*m.Line, m)
	pane, row := sc.Rects[idFiles], sc.Rects[rowPrefix+"0"]
	if row.X != pane.X+m.Step {
		t.Errorf("the first row starts %v into the pane, a step %v", row.X-pane.X, m.Step)
	}
}

// The live samples work by the pointer, each scrolled into view first as
// a person would.
func TestComponentsDemoClicks(t *testing.T) {
	d := start(t, 120, 30)
	char(d, '5')
	for _, id := range []string{rowPrefix + "2", tabPrefix + "1", kit.OptionID(idChoice, 2), kit.OptionID(idIndent, 0), idWrap, idOpen} {
		pressShown(t, d, id)
	}
	s := d.State()
	if s.row != 2 || s.tabs.Active != 1 || s.choice.Selected() != 2 || s.indent.Selected() != 0 || s.wrap.Checked || !s.popover.IsOpen() {
		t.Fatalf("demo state row %d tab %d choice %d indent %d wrap %v popover %v", s.row, s.tabs.Active, s.choice.Selected(), s.indent.Selected(), s.wrap.Checked, s.popover.IsOpen())
	}
	if !strings.Contains(flatest.CleanFrame(d.Frame().Content), "Return opens the file.") {
		t.Error("popover not shown")
	}
	key(d, flatte.KeyEscape)
	if d.State().popover.IsOpen() {
		t.Fatal("Escape kept the popover")
	}
}

// press clicks the middle of node id as the driver last laid it out, as
// a terminal reports a click (the runtime hit-tests it).
func press(t *testing.T, d *flatest.Driver[State], id string) {
	t.Helper()
	r, ok := d.State().rects[id]
	if !ok {
		t.Fatalf("%s is not laid out", id)
	}
	d.Send(flatte.MouseEvent{X: r.X + r.W/2, Y: r.Y + r.H/2, Button: flatte.MouseLeft, Action: flatte.MousePress})
}

// pressShown scrolls (the wheel) until node id, on the page, is in
// view, and clicks it.
func pressShown(t *testing.T, d *flatest.Driver[State], id string) {
	t.Helper()
	for range 200 {
		s := d.State()
		r, ok := s.rects[id]
		if !ok {
			t.Fatalf("%s is not on the page", id)
		}
		v := s.rects[idView]
		// The wheel, not Page Up/Down: the focused control may take those
		// (a slider's).
		wheel := func(b flatte.MouseButton) {
			d.Send(flatte.MouseEvent{X: v.X + 1, Y: v.Y + 1, Button: b, Action: flatte.MousePress})
		}
		switch {
		case r.Y < v.Y:
			wheel(flatte.MouseWheelUp)
		case r.Y+r.H > v.Y+v.H:
			wheel(flatte.MouseWheelDown)
		default:
			press(t, d, id)
			return
		}
	}
	t.Fatalf("%s never came into view", id)
}

// The controls work from the keyboard: Tab walks the focus, typing fills
// the focused field, Space and ←/→ work the focused control.
func TestControlsFocusAndKeys(t *testing.T) {
	d := start(t, 120, 30)
	key(d, flatte.KeyTab)
	if f := d.State().focus; f != "primary" {
		t.Fatalf("first Tab focused %q", f)
	}
	d.Send(flatte.KeyEvent{Key: flatte.KeyTab, Mod: flatte.ModShift})
	d.Send(flatte.KeyEvent{Key: flatte.KeyTab, Mod: flatte.ModShift})
	if f := d.State().focus; f != controls[len(controls)-2] {
		t.Fatalf("Shift-Tab wrapped to %q", f)
	}
	pressShown(t, d, idCase)
	if s := d.State(); !s.matchCase.Checked || s.focus != idCase {
		t.Errorf("clicking a toggle button: on %v, focus %q", s.matchCase.Checked, s.focus)
	}
	char(d, ' ')
	if d.State().matchCase.Checked {
		t.Error("Space did not turn the focused toggle button off")
	}
	pressShown(t, d, idWords)
	if s := d.State(); !s.words.Checked || s.focus != idWords {
		t.Errorf("clicking a toggle button: on %v, focus %q", s.words.Checked, s.focus)
	}
	pressShown(t, d, idQuery)
	for _, r := range "dra" { // the dial keys type while the field has focus
		char(d, r)
	}
	key(d, flatte.KeyBackspace)
	if s := d.State(); s.query.Value != "dr" || s.dial(dialDensity) != 1 || s.focus != idQuery {
		t.Fatalf("typing: query %q density %d focus %q", s.query.Value, s.dial(dialDensity), s.focus)
	}
	key(d, flatte.KeyTab) // → the text area
	key(d, flatte.KeyTab) // → the dropdown
	key(d, flatte.KeyTab) // → check:format
	char(d, ' ')
	if d.State().format.Checked {
		t.Error("Space did not clear the focused checkbox")
	}
	pressShown(t, d, kit.OptionID(idRadio, 0))
	key(d, flatte.KeyRight)
	if s := d.State(); s.radio.Selected() != 1 || s.focus != idRadio {
		t.Errorf("→ on a radio: %d, focus %q", s.radio.Selected(), s.focus)
	}
	pressShown(t, d, idVolume)
	v := d.State().volume.Value
	key(d, flatte.KeyLeft)
	if got := d.State().volume.Value; got >= v {
		t.Errorf("← on the slider: %v from %v", got, v)
	}
	pressShown(t, d, idAutosave)
	if d.State().autosave.Checked {
		t.Error("clicking the switch did not turn it off")
	}
	pressShown(t, d, kit.OptionID(idIndent, 1))
	key(d, flatte.KeyRight)
	if s := d.State(); s.indent.Selected() != 2 {
		t.Errorf("→ on the indent choice: %d", s.indent.Selected())
	}
	key(d, flatte.KeyEscape)
	if f := d.State().focus; f != "" {
		t.Errorf("Esc left focus on %q", f)
	}
	// Every focusable control is on the page.
	for _, id := range controls {
		if _, ok := d.State().rects[d.State().frame(id)]; !ok {
			t.Errorf("control %s not laid out", id)
		}
	}
}

// The Appearance dial pins light or dark: both palettes become one.
func TestAppearanceDial(t *testing.T) {
	s := NewState()
	if s.theme.Dark == s.theme.Light {
		t.Fatal("System should keep two palettes")
	}
	choose(s, idMode, 1)
	if s.theme.Dark != theme.Default().Light {
		t.Error("Light did not pin the light palette")
	}
	choose(s, idMode, 2)
	if s.theme.Light != theme.Default().Dark {
		t.Error("Dark did not pin the dark palette")
	}
}

// The appearance dropdown opens from a click on it, not the theme dial
// (they once shared an ID).
func TestDropdownIsNotTheThemeDial(t *testing.T) {
	d := start(t, 120, 30)
	char(d, '5')
	pressShown(t, d, idSelect)
	if s := d.State(); !s.dropdown.IsOpen() || s.dials[dialTheme].IsOpen() {
		t.Fatalf("dropdown open %v, theme dial open %v", s.dropdown.IsOpen(), s.dials[dialTheme].IsOpen())
	}
}

// Scrolled from top to bottom, the Components page shows every component
// on a card of its own, and a state of each control.
func TestEveryComponentAppears(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5')
	var seen strings.Builder
	for range 60 {
		seen.WriteString(flatest.CleanFrame(d.Frame().Content))
		if s := d.State(); s.scroll[pageComponents] == s.end() {
			break
		}
		key(d, flatte.KeyPageDown)
	}
	all := seen.String()
	for _, want := range []string{
		"Button", "Toggle button", "Action", "Chip", "Keys",
		"Text field", "Text area", "Select", "Checkbox", "Radio", "Switch", "Slider", "Segmented",
		"List row", "Divider", "Tree", "Table", "Card rows", "Paginator",
		"Tabs", "Pane header", "Section", "Setting", "Rule",
		"Badge", "Progress", "Meter", "Spinner", "Scroll bar", "Empty state", "Popover and tooltip",
		// states
		"Disabled primary", "Focused", "Placeholder", "Selection", "Error (app's message)", "Disabled on",
		"Minimum", "Maximum", "5 stops, third", "Selected, list not focused", "Modified, with reset", "Stacked",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("the Components page lacks %q", want)
		}
	}
}

// In a window the page glides: a trackpad's fraction of a line moves it
// that far (the part-way line in OffsetPoints), and its end is found in
// points, where whole cells would stop short.
func TestWindowGlides(t *testing.T) {
	s := NewState()
	s.page = pageComponents
	var fx flatte.Effects[State]
	Handle(s, flatte.LayoutEvent{Line: 17,
		Rects:      map[string]layout.Rect{idView: {X: 25, Y: 2, W: 90, H: 30}, idContent: {X: 25, Y: 2, W: 90, H: 100}},
		PointRects: map[string]layout.PointRect{idView: {X: 200, Y: 40, W: 700, H: 510}, idContent: {X: 200, Y: 40, W: 700, H: 1708.5}},
	}, fx)
	Handle(s, flatte.MouseEvent{X: 50, Y: 10, Button: flatte.MouseWheelDown, Scroll: 0.5, HasPrecise: true}, fx)
	if s.scroll[pageComponents] != 0.5 {
		t.Fatalf("half a line of trackpad scrolled %v", s.scroll[pageComponents])
	}
	sc := s.scrolled(layout.Label{Text: "page"}).(layout.Row).Children[0].(layout.Scroll)
	if sc.OffsetY != 0 || sc.OffsetPoints != 8.5 {
		t.Fatalf("Scroll offset %d lines + %v points, want 0 + 8.5", sc.OffsetY, sc.OffsetPoints)
	}
	key := func(k flatte.Key) { Handle(s, flatte.KeyEvent{Key: k}, fx) }
	key(flatte.KeyEnd)
	if want := (1708.5 - 510) / 17.0; s.scroll[pageComponents] != want {
		t.Fatalf("End at %v lines, want %v", s.scroll[pageComponents], want)
	}
}

// iconNames name every icon layout has, in order.
func TestIconNamesMatchLayout(t *testing.T) {
	if len(iconNames) != int(layout.IconFolders) {
		t.Fatalf("%d icon names for %d icons", len(iconNames), layout.IconFolders)
	}
	if iconNames[layout.IconSearch-1] != "Search" || iconNames[layout.IconGo-1] != "Go" {
		t.Fatal("icon names out of order")
	}
}

// A window follows a drag on the volume slider by the value its events
// carry (whatever the pointer crosses), and Escape's cancel brings back the
// value the drag began at.
func TestVolumeFollowsTheWindowsDrag(t *testing.T) {
	s := NewState()
	at := func(action flatte.MouseAction, v float64, cancel bool) {
		Handle(s, flatte.MouseEvent{Button: flatte.MouseLeft, Action: action, Target: idVolume, Value: v, HasValue: true, Cancel: cancel}, flatte.Effects[State]{})
	}
	at(flatte.MousePress, 0.2, false)
	if s.volume.Value != 0.2 {
		t.Fatalf("a press at 0.2 set the volume to %v", s.volume.Value)
	}
	at(flatte.MouseMotion, 0.85, false)
	if s.volume.Value != 0.85 {
		t.Fatalf("dragging to 0.85 set the volume to %v", s.volume.Value)
	}
	at(flatte.MouseRelease, 0.9, false)
	if s.volume.Value != 0.9 {
		t.Fatalf("releasing at 0.9 set the volume to %v", s.volume.Value)
	}
	at(flatte.MousePress, 0.1, false)
	at(flatte.MouseMotion, 0.4, false)
	at(flatte.MouseRelease, 0.9, true) // Escape: the value before the press
	if s.volume.Value != 0.9 {
		t.Fatalf("a cancelled drag left the volume at %v, want 0.9", s.volume.Value)
	}
}

// TestSpecimenCaptionRhythm: a caption sits one step under its sample in
// a window, whatever the sample: a boxed control's bezel, a toggle's line.
func TestSpecimenCaptionRhythm(t *testing.T) {
	m := layout.Metrics{Column: 7, Line: 19, Step: 8, DefaultPadding: true, ControlHeight: 34,
		Insets: layout.Insets{Vertical: 4, Horizontal: 12, Panel: 12}}
	for _, node := range []layout.Node{
		layout.Button{NodeBase: layout.NodeBase{ID: "s"}, Label: "Commit"},
		layout.Toggle{NodeBase: layout.NodeBase{ID: "s"}, Label: "Option"},
		layout.Input{NodeBase: layout.NodeBase{ID: "s", W: layout.Fixed(10)}, Value: "x"},
	} {
		root := layout.Col{Children: []layout.Node{grid("t", 40, []state{{caption: "Caption", node: node}}), layout.NewSpacer()}}
		s := layout.LayoutScene(root, 400, 200, m)
		sample, caption := s.Rects["s"], s.Rects[captionID("t", 0, 0)]
		if gap := caption.Y - (sample.Y + sample.H); gap != m.Step {
			t.Errorf("%T: caption %v under its sample, want a step", node, gap)
		}
	}
}

// choose opens dial id and clicks its option i, as Handle sees the clicks.
func choose(s *State, id string, i int) {
	for _, target := range []string{id, kit.OptionID(id, i)} {
		for _, a := range []flatte.MouseAction{flatte.MousePress, flatte.MouseRelease} {
			Handle(s, flatte.MouseEvent{Button: flatte.MouseLeft, Action: a, Target: target}, flatte.Effects[State]{})
		}
	}
}
