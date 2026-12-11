// Package windowtest keeps an app's tests off the desktop of the person
// running them. Under go test the window host is quiet on its own: the app
// never activates, its windows are never seen, and no menu bar, cursor,
// sound, notification, dialog or clipboard write reaches the system
// (FLAT_TEST_ONSCREEN=1 shows the windows, to watch a test). Main checks
// that a test run kept to that:
//
//	func TestMain(m *testing.M) { os.Exit(windowtest.Main(m)) }
package windowtest

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// Main runs m and returns its exit code: failing when a test showed a
// window on screen, activated the app or gave it a Dock icon, installed a
// menu bar, or changed the general pasteboard (the user's clipboard).
// With FLAT_TEST_ONSCREEN=1 it reports these without failing.
func Main(m *testing.M) int {
	done := Watch()
	return done(m.Run())
}

// Watch starts watching the desktop from the calling thread, for a
// TestMain that runs m itself (on another goroutine, say, while it serves
// the main thread). done, called on the same thread with m.Run's exit
// code, reports what the run touched and returns the code Main would.
func Watch() (done func(code int) int) {
	stop := watch()
	return func(code int) int {
		marks, blind := stop()
		if blind && testing.Verbose() {
			fmt.Fprintln(os.Stderr, "windowtest: windows on screen are not observable here (sandboxed?); checked the rest")
		}
		if len(marks) == 0 {
			return code
		}
		fmt.Fprintf(os.Stderr, "windowtest: the tests touched the desktop:\n  %s\n", strings.Join(marks, "\n  "))
		if os.Getenv("FLAT_TEST_ONSCREEN") != "1" && code == 0 {
			return 1
		}
		return code
	}
}
