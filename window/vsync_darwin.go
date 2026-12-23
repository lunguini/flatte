package window

import (
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// vsync is a window's CVDisplayLink: it calls the pacer's tick on the main
// thread once per refresh of the window's display while it runs.
//
// It is a CVDisplayLink and not NSView's CADisplayLink: in a process that
// is not linked against AppKit (as every Go program is) a CADisplayLink
// never fires, however it is made and whatever run loop mode it is added
// to, which left every frame to the pacer's grace fallback, a quarter of a
// second late. A CVDisplayLink fires on its own thread; the callback only
// hops to the main thread, one hop in flight per link however fast the
// display refreshes.
type vsync struct {
	id      uintptr
	link    uintptr // the CVDisplayLinkRef
	view    objc.ID
	pending atomic.Bool
}

var (
	cvOnce sync.Once
	cvErr  error

	cvCreate     func(out *uintptr) int32
	cvSetDisplay func(link uintptr, display uint32) int32
	cvSetOutput  func(link, cb, ctx uintptr) int32
	cvStart      func(link uintptr) int32
	cvStop       func(link uintptr) int32
	cvRelease    func(link uintptr)

	vsyncs     sync.Map // id -> *vsync, for the callbacks
	vsyncNext  atomic.Uintptr
	vsyncTick  uintptr // the CVDisplayLink output callback
	vsyncMain  uintptr // the main-queue function it dispatches
	vsyncAsync = func(v *vsync) { dispatchAsyncF(dispatchMainQueue, v.id, vsyncMain) }
)

const frameworkCoreVideo = "/System/Library/Frameworks/CoreVideo.framework/CoreVideo"

// loadCoreVideo binds the CVDisplayLink calls, once.
func loadCoreVideo() error {
	cvOnce.Do(func() {
		lib, err := purego.Dlopen(frameworkCoreVideo, purego.RTLD_GLOBAL|purego.RTLD_LAZY)
		if err != nil {
			cvErr = fmt.Errorf("window: dlopen %s: %w", frameworkCoreVideo, err)
			return
		}
		for _, b := range []struct {
			fn   any
			name string
		}{
			{&cvCreate, "CVDisplayLinkCreateWithActiveCGDisplays"},
			{&cvSetDisplay, "CVDisplayLinkSetCurrentCGDisplay"},
			{&cvSetOutput, "CVDisplayLinkSetOutputCallback"},
			{&cvStart, "CVDisplayLinkStart"},
			{&cvStop, "CVDisplayLinkStop"},
			{&cvRelease, "CVDisplayLinkRelease"},
		} {
			if _, err := purego.Dlsym(lib, b.name); err != nil {
				cvErr = fmt.Errorf("window: dlsym %s: %w", b.name, err)
				return
			}
			purego.RegisterLibFunc(b.fn, lib, b.name)
		}
		// The output callback runs on CoreVideo's thread: it only asks the
		// main thread for the tick, once until that runs.
		vsyncTick = purego.NewCallback(func(_, _, _, _, _, ctx uintptr) int32 {
			if v, ok := vsyncs.Load(ctx); ok && v.(*vsync).pending.CompareAndSwap(false, true) {
				vsyncAsync(v.(*vsync))
			}
			return 0
		})
		vsyncMain = purego.NewCallback(func(ctx uintptr) {
			v, ok := vsyncs.Load(ctx)
			if !ok {
				return
			}
			w := v.(*vsync)
			w.pending.Store(false)
			withPool(func() {
				if st := states[w.view]; st != nil && st.link == w && st.pace != nil {
					st.pace.tick()
				}
			})
		})
	})
	return cvErr
}

// newVsync makes a stopped display link for view; nil when CoreVideo has
// none to give.
func newVsync(view objc.ID) *vsync {
	if loadCoreVideo() != nil {
		return nil
	}
	v := &vsync{id: vsyncNext.Add(1), view: view}
	if cvCreate(&v.link) != 0 || v.link == 0 {
		return nil
	}
	vsyncs.Store(v.id, v)
	if cvSetOutput(v.link, vsyncTick, v.id) != 0 {
		v.close()
		return nil
	}
	return v
}

// start has the link refresh on display (the one the window is on), from
// now.
func (v *vsync) start(window objc.ID) {
	if d := screenNumber(window); d != 0 {
		cvSetDisplay(v.link, d)
	}
	cvStart(v.link)
}

func (v *vsync) stop() { cvStop(v.link) }

// close stops and frees the link.
func (v *vsync) close() {
	cvStop(v.link)
	vsyncs.Delete(v.id)
	cvRelease(v.link)
	v.link = 0
}

// screenNumber is the CGDirectDisplayID of the screen window is on; 0 when
// it is on none.
func screenNumber(window objc.ID) uint32 {
	screen := window.Send(sel("screen"))
	if screen == 0 {
		return 0
	}
	n := screen.Send(sel("deviceDescription")).Send(sel("objectForKey:"), nsString("NSScreenNumber"))
	if n == 0 {
		return 0
	}
	return objc.Send[uint32](n, sel("unsignedIntValue"))
}
