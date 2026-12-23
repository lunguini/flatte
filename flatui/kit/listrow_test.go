package kit

import (
	"strings"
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

// Leading nodes sit between the icon and the title, and the row carries
// its tooltip.
func TestListRowLeadingAndTooltip(t *testing.T) {
	r := ListRow{ID: "r", Leading: []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "n"}, Text: "12"}}, Title: "line", Tooltip: "a/b.go"}
	frame, rects := layout.SolveAndCompose(r.Layout(), 20, 1)
	if rects["n"].X >= rects["r"].X+rects["r"].W || !strings.Contains(frame, "12 line") {
		t.Fatalf("leading not before the title: %q %+v", frame, rects)
	}
	if row := r.Layout().(layout.Row); row.Tooltip != "a/b.go" {
		t.Fatalf("tooltip %q", row.Tooltip)
	}
}

// A Fit that measures rows by Natural keeps a long row while it fits and
// takes the shorter one when it does not.
func TestListRowNaturalChoosesAFit(t *testing.T) {
	long := ListRow{ID: "r", Title: "name.go", Meta: "internal/app"}
	short := ListRow{ID: "r", Title: "name.go"}
	fit := layout.Fit{Preferred: long.Layout(), Measure: long.Natural(), Fallback: short.Layout()}
	if frame, _ := layout.SolveAndCompose(fit, 40, 1); !strings.Contains(frame, "internal/app") {
		t.Fatalf("wide: %q", frame)
	}
	if frame, _ := layout.SolveAndCompose(fit, 14, 1); strings.Contains(frame, "intern") || !strings.Contains(frame, "name.go") {
		t.Fatalf("narrow: %q", frame)
	}
}

// A Glyph takes the icon's column when there is no Icon, in its color.
func TestListRowGlyphInTheIconsPlace(t *testing.T) {
	r := ListRow{ID: "r", Glyph: "=", Title: "2+2"}
	row := r.Layout().(layout.Row)
	icon, ok := row.Children[0].(layout.Icon)
	if !ok || icon.Text != "=" || icon.Name != layout.IconNone || icon.Style.Color != iconColor(r) {
		t.Fatalf("first child %#v", row.Children[0])
	}
	if frame, _ := layout.SolveAndCompose(row, 20, 1); !strings.Contains(frame, "=") || !strings.Contains(frame, "2+2") {
		t.Fatalf("frame %q", frame)
	}
	with := ListRow{ID: "r", Icon: layout.IconFile, Glyph: "=", Title: "x"}.Layout().(layout.Row)
	if ic, ok := with.Children[0].(layout.Icon); !ok || ic.Name != layout.IconFile || len(with.Children) != 2 {
		t.Fatalf("an Icon wins over a Glyph: %#v", with.Children)
	}
}
