//go:build darwin && !wasm

package appkit

import (
	"os"
	"strings"
	"testing"

	"github.com/ebitengine/purego/objc"
)

// The guard reads the window server's list: a window of this process
// that is not fully transparent counts, one of another process or a
// transparent one does not.
func TestWatchDesktopSeesShownWindows(t *testing.T) {
	if err := loadWatch(); err != nil {
		t.Fatal(err)
	}
	withPool(func() {
		real := windowList()
		if real == 0 {
			t.Skip("no window server list (sandboxed?)")
		}
		cfRelease(uintptr(real))
		defer func(f func() objc.ID) { windowList = f }(windowList)
		window := func(pid int, alpha float64) objc.ID {
			keys := []string{"kCGWindowOwnerPID", "kCGWindowAlpha", "kCGWindowName"}
			values := []objc.ID{
				class("NSNumber").Send(sel("numberWithInt:"), int32(pid)),
				class("NSNumber").Send(sel("numberWithDouble:"), alpha),
				nsString("probe"),
			}
			d := class("NSMutableDictionary").Send(sel("dictionary"))
			for i, k := range keys {
				d.Send(sel("setObject:forKey:"), values[i], nsString(k))
			}
			return d
		}
		windowList = func() objc.ID {
			a := class("NSMutableArray").Send(sel("array"))
			a.Send(sel("addObject:"), window(os.Getpid(), 0))   // quiet: transparent
			a.Send(sel("addObject:"), window(os.Getpid()+1, 1)) // another app's
			return a.Send(sel("retain"))
		}
		if found := sampleDesktop(); len(found) != 0 {
			t.Errorf("quiet windows reported: %q", found)
		}
		windowList = func() objc.ID {
			a := class("NSMutableArray").Send(sel("array"))
			a.Send(sel("addObject:"), window(os.Getpid(), 0.5))
			return a.Send(sel("retain"))
		}
		if found := sampleDesktop(); len(found) != 1 || !strings.Contains(found[0], "window showed") {
			t.Errorf("a shown window reported as %q", found)
		}
	})
}
