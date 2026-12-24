package window

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

func BenchmarkSnapshotFrame(b *testing.B) {
	if err := loadFrameworks(); err != nil {
		b.Fatal(err)
	}
	root := func() layout.Node {
		rows := make([]layout.Node, 30)
		for i := range rows {
			rows[i] = layout.Label{NodeBase: layout.NodeBase{H: layout.Fixed(1)}, Text: "row label with some text"}
		}
		return layout.Col{NodeBase: layout.NodeBase{Pad: 1, Bordered: true}, Children: rows}
	}
	app := snapApp(root)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Snapshot(app, Options{Width: 100, Height: 32}, 2); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkLongPageScene is View and layout for a page of files a third of
// the way down, in the window's own fonts: a wrapped paragraph, then rows
// of which one in seven wraps. plain has them all in Children, rows in Rows.
func BenchmarkLongPageScene(b *testing.B) {
	if err := loadFrameworks(); err != nil {
		b.Fatal(err)
	}
	m := metrics()
	fill := layout.NodeBase{W: layout.Grow(1)}
	head := layout.Label{NodeBase: fill, Wrap: true, Text: strings.Repeat("A paragraph over several lines at the top of the page. ", 12)}
	row := func(i int) layout.Node {
		if i%7 == 3 {
			return layout.Label{NodeBase: fill, Wrap: true, Text: fmt.Sprintf("Row %d says more than fits on one line of the page, ", i) + strings.Repeat("and more ", i%23)}
		}
		return layout.Row{
			NodeBase: layout.NodeBase{ID: fmt.Sprintf("row:%d", i), W: layout.Grow(1), H: layout.Points(24), Gap: 1, Box: layout.Box{Round: true, Interactive: true}},
			Align:    layout.AlignCenter,
			Children: []layout.Node{
				layout.Label{NodeBase: fill, Text: fmt.Sprintf("internal/app/file%04d.go", i), Truncate: true},
				layout.Label{Runs: []layout.Run{{Text: fmt.Sprintf("+%d", i), Style: layout.TextStyle{Color: layout.ColorSuccess}}, {Text: " −4", Style: layout.TextStyle{Color: layout.ColorDanger}}}},
			},
		}
	}
	height := func(i int) layout.Size {
		if i%7 == 3 {
			return layout.Auto()
		}
		return layout.Points(24)
	}
	for _, n := range []int{700, 10_000} {
		plain := func() layout.Col {
			kids := []layout.Node{head}
			for i := range n {
				kids = append(kids, row(i))
			}
			return layout.Col{NodeBase: fill, Children: kids}
		}
		rows := func() layout.Col {
			return layout.Col{NodeBase: fill, Children: []layout.Node{head}, Rows: &layout.Rows{Count: n, Height: height, Row: row}}
		}
		for _, page := range []struct {
			name string
			col  func() layout.Col
		}{{"plain", plain}, {"rows", rows}} {
			b.Run(fmt.Sprintf("%s/%d", page.name, n), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					layout.LayoutScene(layout.Scroll{OffsetY: n / 3, OffsetPoints: 5, Child: page.col()}, 900, 680, m)
				}
			})
		}
	}
}
