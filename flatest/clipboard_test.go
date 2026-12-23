package flatest_test

import (
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatest"
)

// The driver keeps a clipboard: SetClipboard writes it, and ReadClipboard
// answers with a ClipboardEvent on Settle, as a host does later.
func TestDriverClipboard(t *testing.T) {
	type st struct{ pasted string }
	d := flatest.Start(flatte.App[st]{
		State: &st{},
		Handle: func(s *st, ev flatte.Event, fx flatte.Effects[st]) {
			switch e := ev.(type) {
			case flatte.KeyEvent:
				if e.Rune == 'c' {
					fx.SetClipboard("copied")
				} else {
					fx.ReadClipboard()
				}
			case flatte.ClipboardEvent:
				s.pasted = e.Text
			}
		},
		View: func(*st, flatte.RenderContext) flatte.Frame { return flatte.Frame{} },
	}, 10)
	defer d.Close()
	d.Send(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'c'})
	if d.Clipboard() != "copied" {
		t.Fatalf("clipboard = %q", d.Clipboard())
	}
	d.SetClipboard("from elsewhere")
	d.Send(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'v'})
	if d.State().pasted != "" {
		t.Fatal("the clipboard answered before Settle")
	}
	d.Settle()
	if d.State().pasted != "from elsewhere" {
		t.Fatalf("pasted %q", d.State().pasted)
	}
}
