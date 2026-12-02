package window

import (
	"reflect"
	"testing"

	"github.com/lunguini/flatte"
)

// Files the system asks a launching app to open arrive with Init's first
// events, after the size; later ones arrive as they come.
func TestOpenFilesQueuedUntilStart(t *testing.T) {
	s := &testState{content: "x"}
	h, b := newTestHost(t, s)
	h.openFiles([]string{"/a/one.md"})
	h.openFiles([]string{"/b/two.go", "/b"})
	h.openFiles(nil) // nothing to open: no event
	if len(s.events) != 0 {
		t.Fatalf("delivered before the app started: %#v", s.events)
	}
	h.start(100, 50)
	want := []flatte.Event{
		flatte.ResizeEvent{Width: h.cols(100), Height: h.lines(50)},
		flatte.OpenFilesEvent{Paths: []string{"/a/one.md", "/b/two.go", "/b"}},
	}
	if !reflect.DeepEqual(s.events, want) {
		t.Fatalf("start events = %#v, want %#v", s.events, want)
	}
	invalidates := b.invalidates
	h.openFiles([]string{"/c/three.txt"})
	h.openFiles(nil)
	want = append(want, flatte.OpenFilesEvent{Paths: []string{"/c/three.txt"}})
	if !reflect.DeepEqual(s.events, want) {
		t.Fatalf("events = %#v, want %#v", s.events, want)
	}
	if b.invalidates == invalidates {
		t.Error("a delivered open did not redraw")
	}
}
