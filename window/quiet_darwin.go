package window

import (
	"os"
	"testing"

	"github.com/ebitengine/purego/objc"
)

// quiet keeps a test binary off the desktop of the person running it: the
// app never activates or shows in the Dock, windows are made and ordered
// but never seen, take no clicks and never become key, and no menu bar,
// status item, global shortcut, cursor, sound, notification, dialog or
// clipboard write reaches the system. Drawing is untouched: a window's
// layer and an offscreen snapshot paint the same pixels either way.
// FLAT_TEST_ONSCREEN=1 shows a test's windows, to watch it.
var quiet = testing.Testing() && os.Getenv("FLAT_TEST_ONSCREEN") != "1"

// NSApplicationActivationPolicyProhibited: no Dock icon, never active.
const nsActivationPolicyProhibited = 2

// quietPasteboard is the private pasteboard a quiet host copies to and
// pastes from, so the user's clipboard stays theirs.
const quietPasteboard = "dev.flatte.window.quiet"

// activationPolicy is the policy an app runs under: want, or prohibited
// when quiet.
func activationPolicy(want int) int {
	if quiet {
		return nsActivationPolicyProhibited
	}
	return want
}

// activateApp brings the app to the front (never when quiet).
func activateApp(nsApp objc.ID) {
	if !quiet {
		nsApp.Send(sel("activateIgnoringOtherApps:"), true)
	}
}

// quietWindow makes a quiet test's window invisible wherever it is
// ordered: fully transparent, without a shadow, and letting clicks through.
func quietWindow(win objc.ID) {
	if !quiet {
		return
	}
	win.Send(sel("setAlphaValue:"), 0.0)
	win.Send(sel("setHasShadow:"), false)
	win.Send(sel("setIgnoresMouseEvents:"), true)
}

// orderFront makes win the key window, in front. When quiet it is ordered
// behind every other window instead, and the key window stays as it was:
// it is visible to AppKit (tabbing, isVisible) and to no one else.
func orderFront(win objc.ID) {
	if quiet {
		win.Send(sel("orderBack:"), objc.ID(0))
		return
	}
	win.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
}

// quietCursor is the cursor a quiet window last set in place of the
// system's (0: the arrow, as at launch).
var quietCursor objc.ID

// setCursor shows c as the pointer; when quiet it is only recorded.
func setCursor(c objc.ID) {
	if quiet {
		quietCursor = c
		return
	}
	c.Send(sel("set"))
}

// currentCursor is the pointer showing: the one recorded when quiet.
func currentCursor() objc.ID {
	if quiet {
		if quietCursor == 0 {
			return class("NSCursor").Send(sel("arrowCursor"))
		}
		return quietCursor
	}
	return class("NSCursor").Send(sel("currentCursor"))
}
