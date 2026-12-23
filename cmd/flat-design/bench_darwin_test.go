package main

import (
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/window"
)

// BenchmarkComponentsWindow is one Components-page frame in a 140×48
// window offscreen, measured and drawn with the system's fonts: the view
// built, laid out in points, and painted.
func BenchmarkComponentsWindow(b *testing.B) {
	s := NewState()
	s.page = pageComponents
	app := flatte.App[State]{State: s, Handle: Handle, View: View}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := window.Snapshot(app, window.Options{Width: 140, Height: 48}, 1); err != nil {
			b.Fatal(err)
		}
	}
}
