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
	s.popover.Open()
	s.dropdown.Open()
}

// pick picks the built-in theme name on the theme dial.
func pick(name string) func(s *State) {
	return func(s *State) {
		for i, n := range theme.Builtin() {
			if n.Name == name {
				s.dials[dialTheme].Select(i)
			}
		}
		s.restyle()
	}
}

// editing has text selected in the live field (focused) and text area.
func editing(s *State) {
	s.page, s.pending = pageComponents, "sec:inputs"
	s.focus = idQuery
	s.query.InsertText("flatui kit")
	s.query.MoveWordLeftSelecting()
	s.notes.MoveTo(2)
	s.notes.MoveDownSelecting()
}

// collectionsScroll is where the Components page shows its Collections
// section's tree, table and card rows (a window at Regular density).
const collectionsScroll = 168

// spacingRulesScroll is where the Space & shape page shows its spacing
// rules (a window at Regular density).
const spacingRulesScroll = 48

// TestGallerySnapshots writes the gallery in a window, dark and light, to
// compare the kit's look by eye: the Components page at its top and
// scrolled down, with its overlays and focus showing, in the Neon and
// Cyberpunk themes (and Cyberpunk's app shell),
// at its Collections, the Colors page, the open dropdown, and the spacing rules. FLAT_GALLERY_SNAPSHOTS=<dir> (it skips otherwise).
func TestGallerySnapshots(t *testing.T) {
	dir := os.Getenv("FLAT_GALLERY_SNAPSHOTS")
	if dir == "" {
		t.Skip("set FLAT_GALLERY_SNAPSHOTS to a directory to write them")
	}
	components := func(s *State) { s.page = pageComponents }
	for _, tc := range []struct {
		name string
		set  func(s *State)
	}{
		{"components", components},
		{"components-scrolled", func(s *State) { components(s); s.scroll[pageComponents] = 64.5 }},
		{"components-states", func(s *State) { components(s); states(s) }},
		{"components-neon", func(s *State) { components(s); pick("neon")(s); states(s) }},                   // the Neon theme: its glow and fades show with focus
		{"components-cyberpunk", func(s *State) { components(s); pick("cyberpunk")(s); s.focus = idQuery }}, // focus, no overlays over the specimens
		{"shell-cyberpunk", func(s *State) { s.page = pageShell; pick("cyberpunk")(s) }},
		{"components-violet", func(s *State) {
			components(s)
			s.dials[dialAccent].Select(3)
			s.restyle()
			s.scroll[pageComponents] = 64.5
		}}, // another accent dial choice, at the Inputs: its deeper fill under white labels and marks
		{"collections", func(s *State) { components(s); s.scroll[pageComponents] = collectionsScroll }},
		{"colors", func(*State) {}},
		{"inputs-editing", editing}, // the live inputs, with selections
		{"select-open", func(s *State) { // the live dropdown open, the dials' closed chevrons over it
			s.page, s.pending, s.focus = pageComponents, "sec:inputs", idSelect
			s.dropdown.Open()
		}},
		{"dial-open", func(s *State) { // the density dial's menu over the Inputs, the radio group focused from the keyboard
			s.page, s.pending, s.focus, s.byKey = pageComponents, "sec:inputs", idRadio, true
			s.dials[dialDensity].Open()
		}},
		{"spacing-rules", func(s *State) { s.page = pageShape; s.scroll[pageShape] = spacingRulesScroll }},
	} {
		t.Run(tc.name, func(t *testing.T) { snapshot(t, dir, tc.name, tc.set) })
	}
}

// snapshot writes the gallery as set leaves it, dark and light.
func snapshot(t *testing.T, dir, name string, set func(*State)) {
	for _, look := range []struct {
		name string
		mode flatte.Appearance
	}{{"dark", flatte.AppearanceDark}, {"light", flatte.AppearanceLight}} {
		s := NewState()
		set(s)
		img, err := window.Snapshot(flatte.App[State]{State: s, Handle: Handle, View: View}, window.Options{Width: 140, Height: 48, Appearance: look.mode}, 2)
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, name+"-"+look.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}
