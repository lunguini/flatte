package kit

import (
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

// A selected row's icon is not recoloured: the fill marks the selection,
// and colour stays free for an app's meanings.
func TestListRowSelectedIconStaysNeutral(t *testing.T) {
	for _, active := range []bool{true, false} {
		r := ListRow{ID: "r", Icon: layout.IconFile, Title: "a.go", Selected: true, Active: active}
		if c := iconColor(r); c == layout.ColorAccent {
			t.Fatalf("selected icon (active %v) is the accent", active)
		}
	}
}
