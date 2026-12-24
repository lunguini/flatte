package flatest_test

import (
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatest"
)

// FocusWindow answers with a WindowFocused, as a host's window does; one
// that is not declared answers nothing.
func TestDriverFocusesDeclaredWindows(t *testing.T) {
	type state struct{ focused []string }
	d := flatest.Start(flatte.App[state]{State: &state{},
		Handle: func(s *state, ev flatte.Event, fx flatte.Effects[state]) {
			switch e := ev.(type) {
			case flatte.WindowEvent:
				s.focused = append(s.focused, e.Window)
			case flatte.KeyEvent:
				fx.FocusWindow("gone")
				fx.FocusWindow("notes")
			}
		},
		View:    func(*state, flatte.RenderContext) flatte.Frame { return flatte.Frame{} },
		Windows: func(*state) []flatte.Window { return []flatte.Window{{ID: "notes"}} },
	}, 10)
	defer d.Close()
	d.State().focused = nil // it had the keyboard as it opened
	d.Send(flatte.KeyEvent{Key: flatte.KeyEnter})
	if d.Settle(); len(d.State().focused) != 1 || d.State().focused[0] != "notes" {
		t.Fatalf("focused %q", d.State().focused)
	}
}
