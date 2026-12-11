package flatte

import "testing"

func TestFramesEqual(t *testing.T) {
	cursor := func(x, y int) *Cursor { return &Cursor{X: x, Y: y} }
	cases := []struct {
		name string
		a, b Frame
		want bool
	}{
		{"both zero", Frame{}, Frame{}, true},
		{"same content", Frame{Content: "x"}, Frame{Content: "x"}, true},
		{"different content", Frame{Content: "x"}, Frame{Content: "y"}, false},
		{"different title", Frame{Title: "a"}, Frame{Title: "b"}, false},
		{"nil vs set cursor", Frame{}, Frame{Cursor: cursor(0, 0)}, false},
		{"equal cursors, distinct pointers", Frame{Cursor: cursor(1, 2)}, Frame{Cursor: cursor(1, 2)}, true},
		{"different cursor position", Frame{Cursor: cursor(1, 2)}, Frame{Cursor: cursor(1, 3)}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := framesEqual(tc.a, tc.b); got != tc.want {
				t.Fatalf("framesEqual = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestTranslucencyLevel: Translucency sets the level, clamped to 0..1;
// Translucent alone stands for DefaultTranslucency; neither is opaque.
func TestTranslucencyLevel(t *testing.T) {
	nan := 0.0
	nan /= nan
	for _, tc := range []struct {
		f    Frame
		want float64
	}{
		{Frame{}, 0},
		{Frame{Translucent: true}, DefaultTranslucency},
		{Frame{Translucency: 0.25}, 0.25},
		{Frame{Translucent: true, Translucency: 0.5}, 0.5},
		{Frame{Translucency: 3}, 1},
		{Frame{Translucency: -1}, 0},
		{Frame{Translucency: nan}, 0},
		{Frame{Translucent: true, Translucency: nan}, DefaultTranslucency},
	} {
		if got := tc.f.TranslucencyLevel(); got != tc.want {
			t.Errorf("%+v: %v, want %v", tc.f, got, tc.want)
		}
	}
}
