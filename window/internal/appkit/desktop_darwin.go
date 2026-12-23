//go:build darwin && !wasm

package appkit

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const frameworkCoreGraphics = "/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics"

// kCGWindowListOptionOnScreenOnly, kCGNullWindowID.
const cgWindowListOnScreenOnly = 1

var (
	watchOnce sync.Once
	watchErr  error

	cgWindowListCopyWindowInfo func(option, relativeTo uint32) uintptr
	cfRelease                  func(uintptr)
	nsAppSymbol                uintptr
)

func loadWatch() error {
	watchOnce.Do(func() {
		if watchErr = load(); watchErr != nil {
			return
		}
		cg, err := purego.Dlopen(frameworkCoreGraphics, purego.RTLD_GLOBAL|purego.RTLD_LAZY)
		if err != nil {
			watchErr = fmt.Errorf("appkit: dlopen %s: %w", frameworkCoreGraphics, err)
			return
		}
		purego.RegisterLibFunc(&cgWindowListCopyWindowInfo, cg, "CGWindowListCopyWindowInfo")
		purego.RegisterLibFunc(&cfRelease, cg, "CFRelease")
		cocoa, err := purego.Dlopen(frameworkCocoa, purego.RTLD_GLOBAL|purego.RTLD_LAZY)
		if err != nil {
			watchErr = fmt.Errorf("appkit: dlopen %s: %w", frameworkCocoa, err)
			return
		}
		if nsAppSymbol, err = purego.Dlsym(cocoa, "NSApp"); err != nil {
			watchErr = fmt.Errorf("appkit: dlsym NSApp: %w", err)
		}
	})
	return watchErr
}

// WatchDesktop watches what this process does to the desktop of the person
// running it, until the returned stop, which reports each intrusion seen:
// a window of the process on screen and not fully transparent, the app
// active or in the Dock, a menu bar installed, the general pasteboard
// (the user's clipboard) changed. Windows and activation are sampled every
// few milliseconds from another thread; stop checks everything once more
// and must run on the thread that called WatchDesktop.
func WatchDesktop() (stop func() []string) {
	if err := loadWatch(); err != nil {
		return func() []string { return []string{err.Error()} }
	}
	board := pasteboardChanges()
	var (
		mu    sync.Mutex
		seen  = map[string]bool{}
		marks []string
	)
	note := func(found []string) {
		mu.Lock()
		defer mu.Unlock()
		for _, m := range found {
			if !seen[m] {
				seen[m] = true
				marks = append(marks, m)
			}
		}
	}
	done, finished := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(finished)
		runtime.LockOSThread() // one autorelease pool per sample, on this thread
		tick := time.NewTicker(5 * time.Millisecond)
		defer tick.Stop()
		for {
			withPool(func() { note(sampleDesktop()) })
			select {
			case <-done:
				return
			case <-tick.C:
			}
		}
	}()
	return func() []string {
		close(done)
		<-finished
		withPool(func() {
			found := sampleDesktop()
			if app := nsApp(); app != 0 && app.Send(sel("mainMenu")) != 0 {
				found = append(found, "a menu bar was installed")
			}
			if now := pasteboardChanges(); now != board {
				found = append(found, fmt.Sprintf("the general pasteboard changed (%d → %d)", board, now))
			}
			note(found)
		})
		mu.Lock()
		defer mu.Unlock()
		return marks
	}
}

// WindowsObservable reports whether WatchDesktop can see this process's
// windows: a sandbox may keep the window server's list from it.
func WindowsObservable() bool {
	if loadWatch() != nil {
		return false
	}
	var ok bool
	withPool(func() {
		if list := windowList(); list != 0 {
			cfRelease(uintptr(list))
			ok = true
		}
	})
	return ok
}

// windowList is the windows on screen, as the window server lists them:
// an array of dictionaries the caller releases.
var windowList = func() objc.ID { return objc.ID(cgWindowListCopyWindowInfo(cgWindowListOnScreenOnly, 0)) }

// nsApp is the NSApp global: 0 until the process made its application.
func nsApp() objc.ID {
	addr := nsAppSymbol
	return **(**objc.ID)(unsafe.Pointer(&addr))
}

func pasteboardChanges() int {
	var n int
	withPool(func() { n = objc.Send[int](class("NSPasteboard").Send(sel("generalPasteboard")), sel("changeCount")) })
	return n
}

// sampleDesktop is what shows of the process now: its visible windows, and
// whether it is active or has a Dock icon.
func sampleDesktop() []string {
	var found []string
	me := class("NSRunningApplication").Send(sel("currentApplication"))
	if objc.Send[bool](me, sel("isActive")) {
		found = append(found, "the app was activated")
	}
	if objc.Send[int](me, sel("activationPolicy")) == 0 {
		found = append(found, "the app took a Dock icon (regular activation policy)")
	}
	list := windowList()
	if list == 0 {
		return found
	}
	defer cfRelease(uintptr(list))
	pid := os.Getpid()
	for i := range objc.Send[uint](list, sel("count")) {
		info := list.Send(sel("objectAtIndex:"), i)
		owner := info.Send(sel("objectForKey:"), nsString("kCGWindowOwnerPID"))
		if owner == 0 || objc.Send[int](owner, sel("intValue")) != pid {
			continue
		}
		alpha := info.Send(sel("objectForKey:"), nsString("kCGWindowAlpha"))
		if alpha != 0 && objc.Send[float64](alpha, sel("doubleValue")) == 0 {
			continue
		}
		name := plainString(info.Send(sel("objectForKey:"), nsString("kCGWindowName")))
		found = append(found, fmt.Sprintf("a window showed on screen (%q)", name))
	}
	return found
}
