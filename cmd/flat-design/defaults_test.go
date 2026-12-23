package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatest"
	"github.com/lunguini/flatte/flatui/kit"
)

// The dials, the dropdown and the popover are flatui's, with a native
// menu's dismissal: a click outside closes the one open and goes no
// further (the checkbox under it keeps its value).
func TestOpenMenusTakeTheClickOutside(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5')
	pressShown(t, d, idFormat) // in view, focused
	format := d.State().format.Checked
	press(t, d, idDensity)
	press(t, d, idFormat)
	if s := d.State(); s.dials[dialDensity].IsOpen() || s.format.Checked != format {
		t.Fatalf("a click outside the density menu: open %v, checkbox toggled %v", s.dials[dialDensity].IsOpen(), s.format.Checked != format)
	}
	pressShown(t, d, idOpen)
	if !d.State().popover.IsOpen() {
		t.Fatal("the trigger did not open the popover")
	}
	press(t, d, idFormat)
	if s := d.State(); s.popover.IsOpen() || s.format.Checked != format {
		t.Fatalf("a click outside the popover: open %v, checkbox toggled %v", s.popover.IsOpen(), s.format.Checked != format)
	}
}

func TestPageChangeClearsComponentFocus(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5')
	pressShown(t, d, idQuery)
	press(t, d, pageID(pageColors))
	if s := d.State(); s.focus != "" || s.byKey {
		t.Fatalf("page change kept hidden focus %q (keyboard %v)", s.focus, s.byKey)
	}
	char(d, 'q')
	if !d.Quit() || d.State().query.Value != "" {
		t.Fatalf("q after page change: quit %v, query %q", d.Quit(), d.State().query.Value)
	}
}

func TestCtrlTabChangesTheDocument(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5')
	d.Send(flatte.KeyEvent{Key: flatte.KeyTab, Mod: flatte.ModCtrl})
	if s := d.State(); s.tabs.Active != 1 || s.focus != "" {
		t.Fatalf("Ctrl+Tab: active tab %d, focus %q", s.tabs.Active, s.focus)
	}
	d.Send(flatte.KeyEvent{Key: flatte.KeyTab, Mod: flatte.ModCtrl | flatte.ModShift})
	if s := d.State(); s.tabs.Active != 0 || s.focus != "" {
		t.Fatal("reverse tab switch changed focus or missed the previous document")
	}
}

func TestDismissedPopupTakesTheWholeSliderGesture(t *testing.T) {
	s := NewState()
	s.page = pageComponents
	s.dials[dialDensity].Open()
	for _, e := range []flatte.MouseEvent{
		{Button: flatte.MouseLeft, Action: flatte.MousePress, Target: idVolume, Value: 0.1, HasValue: true},
		{Button: flatte.MouseLeft, Action: flatte.MouseMotion, Target: idVolume, Value: 0.2, HasValue: true},
		{Button: flatte.MouseLeft, Action: flatte.MouseRelease, Target: idVolume, Value: 0.3, HasValue: true},
	} {
		Handle(s, e, flatte.Effects[State]{})
	}
	if s.dials[dialDensity].IsOpen() || s.volume.Value != 0.6 {
		t.Fatalf("dismissal left menu open %v or changed volume to %v", s.dials[dialDensity].IsOpen(), s.volume.Value)
	}
}

func TestChevronCaptionFitsEveryDensity(t *testing.T) {
	for density := range densities {
		s := NewState()
		s.page = pageShape
		s.dials[dialDensity].Select(density)
		s.restyle()
		d := flatest.StartWith(flatte.App[State]{State: s, Handle: Handle, View: View, ContextMenu: ContextMenu}, flatest.Options{Width: 140, Height: 160, Theme: &s.theme})
		frame := flatest.CleanFrame(d.Frame().Content)
		d.Close()
		want := fmt.Sprintf("Chevron inset %gpt", s.theme.Size.ControlInset)
		if !strings.Contains(frame, want) {
			t.Errorf("density %s: caption %q is not visible in the frame", densityNames[density], want)
		}
	}
}

func TestShellShowsNamedSessionStatesAtEverydayWidths(t *testing.T) {
	for _, width := range []int{120, 140} {
		d := start(t, width, 40)
		char(d, '6')
		frame := flatest.CleanFrame(d.Frame().Content)
		for _, want := range []string{"Index workspace symbols", "Needs input", "Complete"} {
			if !strings.Contains(frame, want) {
				t.Errorf("width %d: shell lacks %q:\n%s", width, want, frame)
			}
		}
	}
}

// An open dial takes the keys: type-ahead highlights by name, Enter
// chooses; and the page's own keys wait until it closes.
func TestDialTypeAhead(t *testing.T) {
	d := start(t, 120, 40)
	press(t, d, idDensity)
	char(d, 'c') // the first option starting with c, then the next
	char(d, 'c')
	key(d, flatte.KeyEnter)
	if s := d.State(); s.dials[dialDensity].IsOpen() || s.dial(dialDensity) != 2 {
		t.Fatalf("typing cc chose density %d (open %v)", s.dial(dialDensity), s.dials[dialDensity].IsOpen())
	}
	press(t, d, idShape)
	char(d, '3') // no shape by that name, and no page change while open
	if s := d.State(); s.page != pageColors || !s.dials[dialShape].IsOpen() {
		t.Fatalf("a key went past the open shape menu: page %d", s.page)
	}
	key(d, flatte.KeyEscape)
	if d.State().dials[dialShape].IsOpen() {
		t.Fatal("Esc left the shape menu open")
	}
}

// A click focuses a control without its ring; Tab shows it (as a Mac
// does). A text input rings either way.
func TestFocusRingOnlyFromTheKeyboard(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5')
	pressShown(t, d, idFormat)
	if s := d.State(); s.focus != idFormat || s.ring(idFormat) {
		t.Fatalf("a click: focus %q, ring %v", s.focus, s.ring(idFormat))
	}
	key(d, flatte.KeyTab)
	if s := d.State(); s.focus != idTrim || !s.ring(idTrim) {
		t.Fatalf("Tab: focus %q, ring %v", s.focus, s.ring(idTrim))
	}
	pressShown(t, d, idQuery)
	if !d.State().ring(idQuery) {
		t.Fatal("a clicked text field shows no ring")
	}
}

// The inline controls step with the arrows and jump with Home/End; the
// slider pages and jumps; Space flips a toggle button.
func TestControlKeysAreTheWidgets(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5')
	pressShown(t, d, kit.OptionID(idChoice, 0))
	key(d, flatte.KeyEnd)
	if c := d.State().choice.Selected(); c != 2 {
		t.Fatalf("End on the segmented control: %d", c)
	}
	key(d, flatte.KeyHome)
	if c := d.State().choice.Selected(); c != 0 {
		t.Fatalf("Home on the segmented control: %d", c)
	}
	pressShown(t, d, idVolume)
	key(d, flatte.KeyEnd)
	if v := d.State().volume.Value; v != 1 {
		t.Fatalf("End on the slider: %v", v)
	}
	key(d, flatte.KeyPageDown)
	if v := d.State().volume.Value; v < 0.79 || v > 0.81 {
		t.Fatalf("Page Down on the slider: %v", v)
	}
	pressShown(t, d, idCase)
	on := d.State().matchCase.Checked
	char(d, ' ')
	if d.State().matchCase.Checked == on {
		t.Fatal("Space did not flip the toggle button")
	}
	// A key no control takes is the page's: q still quits from a radio.
	pressShown(t, d, kit.OptionID(idRadio, 1))
	char(d, 'q')
	if !d.Quit() {
		t.Fatal("q on a radio did not quit")
	}
}

// The live tab strip is a flatui.TabStrip: a click shows a tab, ⇧⌘] the
// next (wrapping), and a drag reorders the tabs.
func TestLiveTabStrip(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5')
	pressShown(t, d, tabPrefix+"1")
	d.Send(flatte.MouseEvent{Button: flatte.MouseLeft, Action: flatte.MouseRelease})
	if a := d.State().tabs.Active; a != 1 {
		t.Fatalf("a click showed tab %d", a)
	}
	cmd := flatte.ModShift | flatte.ModSuper
	d.Send(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: ']', Mod: cmd})
	d.Send(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: ']', Mod: cmd})
	if a := d.State().tabs.Active; a != 0 {
		t.Fatalf("⇧⌘] twice from tab 1 showed %d", a)
	}
	from, to := d.State().rects[tabPrefix+"0"], d.State().rects[tabPrefix+"2"]
	d.Send(flatte.MouseEvent{X: from.X + 1, Y: from.Y, Button: flatte.MouseLeft, Action: flatte.MousePress})
	d.Send(flatte.MouseEvent{X: to.X + to.W - 1, Y: to.Y, Button: flatte.MouseLeft, Action: flatte.MouseMotion})
	d.Send(flatte.MouseEvent{X: to.X + to.W - 1, Y: to.Y, Button: flatte.MouseLeft, Action: flatte.MouseRelease})
	if s := d.State(); s.tabDocs[2].Label != "main.go" || s.tabs.Active != 2 {
		t.Fatalf("dragging main.go last: %v, active %d", s.tabDocs, s.tabs.Active)
	}
}

func TestSelectionEdgeToggleSurvivesRestyle(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5')
	if d.State().theme.HideSelectionEdge {
		t.Fatal("edge hidden by default")
	}
	pressShown(t, d, idEdge)
	if !d.State().theme.HideSelectionEdge {
		t.Fatal("edge still visible")
	}
	char(d, 't')
	if !d.State().theme.HideSelectionEdge {
		t.Fatal("theme change reset the edge")
	}
	pressShown(t, d, idEdge)
	if d.State().theme.HideSelectionEdge {
		t.Fatal("edge still hidden")
	}
}

// An open popover has the keyboard: Enter works no control under it, and
// Tab closes it before moving focus, so a menu never opens beside it.
func TestOpenPopoverHasTheKeyboard(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5')
	pressShown(t, d, idSelect) // the dropdown takes focus
	key(d, flatte.KeyEscape)
	pressShown(t, d, idOpen)
	key(d, flatte.KeyEnter)
	if s := d.State(); !s.popover.IsOpen() || s.dropdown.IsOpen() {
		t.Fatalf("Enter: popover open %v, dropdown open %v", s.popover.IsOpen(), s.dropdown.IsOpen())
	}
	char(d, '1')
	if s := d.State(); s.page != pageComponents {
		t.Fatalf("a page key went under the popover, to page %d", s.page)
	}
	key(d, flatte.KeyTab)
	if s := d.State(); s.popover.IsOpen() || s.focus == idSelect {
		t.Fatalf("Tab: popover open %v, focus %q", s.popover.IsOpen(), s.focus)
	}
	for d.State().focus != idSelect {
		key(d, flatte.KeyTab)
	}
	key(d, flatte.KeyEnter)
	if s := d.State(); s.popover.IsOpen() || !s.dropdown.IsOpen() {
		t.Fatalf("Tab then Enter: popover open %v, dropdown open %v", s.popover.IsOpen(), s.dropdown.IsOpen())
	}
	key(d, flatte.KeyEscape)
	pressShown(t, d, idOpen)
	key(d, flatte.KeyCtrlC)
	if !d.Quit() {
		t.Fatal("Ctrl+C under a popover did not quit")
	}
}

// Leaving the page closes what is open on it: a hidden popover or menu
// would swallow the next click.
func TestPageChangeClosesOpenPopups(t *testing.T) {
	s := NewState()
	s.page = pageComponents
	s.popover.Open()
	s.dropdown.Open()
	s.setPage(pageColors)
	if s.popover.IsOpen() || s.dropdown.IsOpen() {
		t.Fatalf("left open: popover %v, dropdown %v", s.popover.IsOpen(), s.dropdown.IsOpen())
	}
	Handle(s, flatte.MouseEvent{Button: flatte.MouseLeft, Action: flatte.MousePress, Target: pageID(pageType)}, flatte.Effects[State]{})
	if s.page != pageType {
		t.Fatalf("the next click was swallowed: page %d", s.page)
	}
}
