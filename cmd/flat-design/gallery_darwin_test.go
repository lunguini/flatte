package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/theme"
	"github.com/lunguini/flatte/window"
)

// states puts focus on a field and opens the dropdown and the popover.
func states(s *State) {
	s.focus = idQuery
	s.popover = true
	s.dropdown.Open()
}

// neon picks the Neon theme on the theme dial.
func neon(s *State) {
	for i, n := range theme.Builtin() {
		if n.Name == "neon" {
			s.builtin = i
		}
	}
	s.restyle()
}

// TestGallerySnapshots writes the Components page in a window, dark and
// light, at rest and with its overlays and focus showing, to compare the
// kit's look by eye: FLAT_GALLERY_SNAPSHOTS=<dir> (it skips otherwise).
func TestGallerySnapshots(t *testing.T) {
	dir := os.Getenv("FLAT_GALLERY_SNAPSHOTS")
	if dir == "" {
		t.Skip("set FLAT_GALLERY_SNAPSHOTS to a directory to write them")
	}
	for _, tc := range []struct {
		name string
		set  func(s *State)
	}{
		{"gallery", func(*State) {}},
		{"gallery-states", states},
		{"gallery-neon", func(s *State) { neon(s); states(s) }}, // the Neon theme: its glow and fades show with focus
	} {
		for _, look := range []struct {
			name string
			mode flatte.Appearance
		}{{"dark", flatte.AppearanceDark}, {"light", flatte.AppearanceLight}} {
			s := NewState()
			s.page = pageComponents
			tc.set(s)
			img, err := window.Snapshot(flatte.App[State]{State: s, Handle: Handle, View: View}, window.Options{Width: 150, Height: 150, Appearance: look.mode}, 2)
			if err != nil {
				t.Fatal(err)
			}
			f, err := os.Create(filepath.Join(dir, tc.name+"-"+look.name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, img); err != nil {
				t.Fatal(err)
			}
			f.Close()
		}
	}
}
