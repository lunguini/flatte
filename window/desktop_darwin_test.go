package window

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte"
)

var desktopServicePasteboardSequence atomic.Uint64
var desktopTestPasteboardText atomic.Value
var desktopTestPasteboardClassOnce sync.Once
var desktopTestPasteboardClass objc.Class
var desktopTestPasteboardClassErr error

func TestDesktopNativeServicesProviderABI(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	if err := loadDesktopNative(); err != nil {
		t.Fatal(err)
	}
	var events []flatte.Event
	withPool(func() {
		target := objc.ID(desktopNative.target).Send(sel("new"))
		defer target.Send(sel("release"))
		d := &nativeDesktop{target: target, send: func(ev flatte.Event) { events = append(events, ev) }}
		desktopCurrent = d
		defer func() { desktopCurrent = nil }()
		if !objc.Send[bool](target, sel("respondsToSelector:"), sel("receiveText:userData:error:")) {
			t.Fatal("provider selector absent")
		}
		board, setBoard, releaseBoard := newDesktopServiceTestPasteboard(t)
		if board == 0 {
			t.Fatal("could not create private pasteboard")
		}
		defer releaseBoard()
		text := "harmless exact selection\n日本語 <literal>"
		setBoard(text)
		if got := plainString(board.Send(sel("stringForType:"), nsString(nsPasteboardTypeString))); got != text {
			t.Fatalf("private pasteboard contains %q, want %q", got, text)
		}
		var nativeError objc.ID
		target.Send(sel("receiveText:userData:error:"), board, nsString("capture"), &nativeError)
		if nativeError != 0 {
			t.Fatalf("service error %s", plainString(nativeError))
		}
		if len(events) != 0 {
			t.Fatal("service mutated app inside native callback")
		}
		runPosted()
		if len(events) != 1 || events[0] != (flatte.DesktopEvent{ID: "capture", Source: "service", Text: text}) {
			t.Fatalf("events %#v", events)
		}
		events = nil
		setBoard("")
		target.Send(sel("receiveText:userData:error:"), board, nsString("capture"), &nativeError)
		runPosted()
		if nativeError == 0 || len(events) != 1 || events[0].(flatte.DesktopEvent).Error == "" || events[0].(flatte.DesktopEvent).Text != "" {
			t.Fatalf("empty selection error missing: %#v", events)
		}
		events = nil
		setBoard(strings.Repeat("x", maxDesktopSelection+1))
		target.Send(sel("receiveText:userData:error:"), board, nsString("capture"), &nativeError)
		runPosted()
		if len(events) != 1 || events[0].(flatte.DesktopEvent).Error == "" || events[0].(flatte.DesktopEvent).Text != "" {
			t.Fatalf("large selection accepted")
		}
	})
}

// newDesktopServiceTestPasteboard prefers a unique named NSPasteboard. Some
// test sandboxes cannot reach the pasteboard server, so use an in-process
// Objective-C object with the same stringForType: contract there instead.
func newDesktopServiceTestPasteboard(t *testing.T) (objc.ID, func(string), func()) {
	t.Helper()
	name := fmt.Sprintf("flatte-test-desktop-service-%d-%d", os.Getpid(), desktopServicePasteboardSequence.Add(1))
	if board := class("NSPasteboard").Send(sel("pasteboardWithName:"), nsString(name)); board != 0 {
		set := func(value string) {
			board.Send(sel("clearContents"))
			board.Send(sel("setString:forType:"), nsString(value), nsString(nsPasteboardTypeString))
		}
		set("pasteboard fixture probe")
		if got := plainString(board.Send(sel("stringForType:"), nsString(nsPasteboardTypeString))); got == "pasteboard fixture probe" {
			return board, set, func() { board.Send(sel("releaseGlobally")) }
		}
		board.Send(sel("releaseGlobally"))
	}
	desktopTestPasteboardClassOnce.Do(func() {
		desktopTestPasteboardClass, desktopTestPasteboardClassErr = objc.RegisterClass(
			"FlatteDesktopTestPasteboard", objc.GetClass("NSObject"), nil, nil,
			[]objc.MethodDef{{Cmd: sel("stringForType:"), Fn: func(_ objc.ID, _ objc.SEL, typ objc.ID) objc.ID {
				if plainString(typ) != nsPasteboardTypeString {
					return 0
				}
				value, _ := desktopTestPasteboardText.Load().(string)
				return nsString(value)
			}}},
		)
	})
	if desktopTestPasteboardClassErr != nil {
		t.Fatalf("register test pasteboard: %v", desktopTestPasteboardClassErr)
	}
	board := objc.ID(desktopTestPasteboardClass).Send(sel("new"))
	return board, func(value string) { desktopTestPasteboardText.Store(value) }, func() { board.Send(sel("release")) }
}
