package main

import (
	"testing"

	"github.com/lunguini/flatte"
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
