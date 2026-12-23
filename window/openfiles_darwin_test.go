package window

import (
	"reflect"
	"testing"
)

// The app delegate hands the files Launch Services asks it to open to the
// host, skipping URLs that are not files.
func TestDelegateOpenURLs(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	var got [][]string
	defer func(open func([]string)) { delegateOpen = open }(delegateOpen)
	delegateOpen = func(paths []string) { got = append(got, paths) }
	withPool(func() {
		delegate, err := newDelegate(func() {})
		if err != nil {
			t.Fatal(err)
		}
		defer delegate.Send(sel("release"))
		urls := class("NSMutableArray").Send(sel("array"))
		urls.Send(sel("addObject:"), class("NSURL").Send(sel("fileURLWithPath:"), nsString("/tmp/read me.md")))
		urls.Send(sel("addObject:"), class("NSURL").Send(sel("URLWithString:"), nsString("penne://open/x")))
		urls.Send(sel("addObject:"), class("NSURL").Send(sel("fileURLWithPath:"), nsString("/tmp")))
		app := class("NSApplication").Send(sel("sharedApplication"))
		delegate.Send(sel("application:openURLs:"), app, urls)
	})
	if want := [][]string{{"/tmp/read me.md", "/tmp"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("opened %q, want %q", got, want)
	}
}
