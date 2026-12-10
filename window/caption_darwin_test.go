package window

import (
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

// A caption is tracked out by the type scale's tracking: wider than the
// same text in the same size and weight without it.
func TestCaptionIsTracked(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	cap := darkTheme.styleFont(layout.TextStyle{Role: layout.TextCaption})
	plain := darkTheme.styleFont(resolveStyle(layout.TextStyle{Role: layout.TextCaption}, darkTheme.pal, darkTheme.ts))
	if cap.kern <= 0 || plain.kern != 0 {
		t.Fatalf("kern: caption %v, plain %v", cap.kern, plain.kern)
	}
	if w, p := cap.width("FILES"), plain.width("FILES"); w <= p {
		t.Errorf("tracked caption %v not wider than %v", w, p)
	}
}
