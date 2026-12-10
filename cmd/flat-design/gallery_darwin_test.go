package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/window"
)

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
		{"gallery-states", func(s *State) { // focus on a field, the dropdown and the popover open
			s.focus = idQuery
			s.popover = true
			s.dropdown.Open()
		}},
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
