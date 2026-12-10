package window

import (
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte"
)

// modsUI records the modifier changes a view hands the host.
type modsUI struct {
	ui
	got []flatte.Mod
}

func (m *modsUI) modifiers(mod flatte.Mod)          { m.got = append(m.got, mod) }
func (m *modsUI) refreshPointer() (pointer, string) { return pointerArrow, "" }

// A lone modifier pressed and released reaches the host as flagsChanged:
// held modifiers, then none. Two Shift taps are two such pairs, which is
// all an app needs to tell a double tap.
func TestFlagsChangedReportsLoneModifiers(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	const (
		nsEventFlagsChanged = 12
		keyShift            = 56
		keyCommand          = 55
	)
	onMain(func() {
		cls, err := registerViewClass()
		if err != nil {
			t.Error(err)
			return
		}
		view := objc.ID(cls).Send(sel("alloc")).Send(sel("initWithFrame:"), cgRect(0, 0, 10, 10))
		defer view.Send(sel("release"))
		rec := &modsUI{}
		st := &windowState{view: view, ui: rec}
		register(st)
		defer unregister(st)
		flags := func(code uint16, mask uint) {
			ev := class("NSEvent").Send(sel("keyEventWithType:location:modifierFlags:timestamp:windowNumber:context:characters:charactersIgnoringModifiers:isARepeat:keyCode:"),
				uint(nsEventFlagsChanged), CGPoint{}, mask, 0.0, 0, objc.ID(0), nsString(""), nsString(""), false, code)
			if ev == 0 {
				t.Error("no flagsChanged event")
				return
			}
			view.Send(sel("flagsChanged:"), ev)
		}
		flags(keyShift, macShift)
		flags(keyShift, 0)
		flags(keyShift, macShift)
		flags(keyShift, 0)
		flags(keyCommand, macCommand)
		flags(keyShift, macCommand|macShift)
		flags(keyCommand, macShift)
		flags(keyShift, 0)
		want := []flatte.Mod{
			flatte.ModShift, 0, flatte.ModShift, 0,
			flatte.ModSuper, flatte.ModSuper | flatte.ModShift, flatte.ModShift, 0,
		}
		if !slices.Equal(rec.got, want) {
			t.Errorf("modifiers = %v, want %v", rec.got, want)
		}
	})
}
