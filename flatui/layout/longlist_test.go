package layout

import (
	"fmt"
	"strings"
	"testing"
)

// longPage is a scrolled page of about rows rows of different heights, as a
// review page has: a header of wrapped text, then files — a divider line
// every tenth, a row of labels with styled counts, and six short rows under
// each. Each is one entry of the page's Col.
type longPage struct{ files int }

func pageOf(rows int) longPage { return longPage{files: (rows + 6) / 7} }

func (p longPage) header() Node {
	para := Label{NodeBase: NodeBase{W: Grow(1)}, Wrap: true, Selectable: true,
		Text: strings.Repeat("Make the long pages scroll smoothly without changing what any of them shows. ", 6)}
	return Col{NodeBase: NodeBase{ID: "head", W: Grow(1), Gap: 1}, Children: []Node{
		Label{NodeBase: NodeBase{W: Grow(1)}, Text: "You", Style: TextStyle{Role: TextMeta}, Wrap: true}, para, Rule{}, para, para, Rule{},
	}}
}

func (p longPage) file(i int) Node {
	id := fmt.Sprintf("file:%d", i)
	return Row{
		NodeBase: NodeBase{ID: id, W: Grow(1), H: Points(24).Cells(1), Gap: 1, Tooltip: "Open", Box: Box{Round: true, Interactive: true, Selected: i == 3}},
		Align:    AlignCenter,
		Children: []Node{
			Label{NodeBase: NodeBase{W: Fixed(2)}, Text: "M", Style: TextStyle{Bold: true, Color: ColorWarning}},
			Label{NodeBase: NodeBase{W: Grow(1)}, Text: fmt.Sprintf("internal/app/dir%02d/file%03d.go", i%17, i), Truncate: true, KeepEnd: 10},
			Label{Text: "3 left", Style: TextStyle{Role: TextMeta}},
			Label{Runs: []Run{{Text: fmt.Sprintf("+%d", i*3), Style: TextStyle{Color: ColorSuccess}}, {Text: " "}, {Text: "−4", Style: TextStyle{Color: ColorDanger}}}},
		},
	}
}

func (p longPage) symbol(i, k int) Node {
	kids := []Node{
		Label{Text: "func", Style: TextStyle{Role: TextMeta}},
		Label{NodeBase: NodeBase{W: Grow(1)}, Text: fmt.Sprintf("(*Server).handle%d_%d", i, k), Truncate: true},
	}
	row := Row{NodeBase: NodeBase{ID: fmt.Sprintf("sym:%d:%d", i, k), W: Grow(1), PadLeft: 3, Gap: 1, Box: Box{Interactive: true}}, Children: kids}
	if k != 2 {
		return row
	}
	return Col{NodeBase: NodeBase{W: Grow(1)}, Children: []Node{row, // one of a file's rows says more, on as many lines as it takes
		Label{NodeBase: NodeBase{W: Grow(1), PadLeft: 5}, Text: "called from the session loop and from every test that drives it by hand, " + strings.Repeat("and more ", i%9), Wrap: true},
	}}
}

// A block of ten files is a divider and the ten, seven rows each.
const pageBlock = 1 + 10*7

func (p longPage) count() int { return p.files*7 + (p.files+9)/10 }

func (p longPage) row(at int) Node {
	block, in := at/pageBlock, at%pageBlock
	if in == 0 {
		return Label{NodeBase: NodeBase{ID: fmt.Sprintf("group:%d", block), W: Grow(1), PadTop: 1}, Text: fmt.Sprintf("Group %d", block), Style: TextStyle{Role: TextCaption}}
	}
	i, k := block*10+(in-1)/7, (in-1)%7
	if k == 0 {
		return p.file(i)
	}
	return p.symbol(i, k-1)
}

// height is row at's height where the app knows it: not of the entries
// with wrapped text, nor of a divider.
func (p longPage) height(at int) Size {
	switch in := at % pageBlock; {
	case in == 0 || (in-1)%7 == 3:
		return Auto()
	case (in-1)%7 == 0:
		return Points(24).Cells(1)
	}
	return Fixed(1)
}

// rows is every entry after the header.
func (p longPage) rows() []Node {
	out := make([]Node, p.count())
	for i := range out {
		out[i] = p.row(i)
	}
	return out
}

// lazy is the page with its entries in Rows, their heights told by height.
func (p longPage) lazy(offset int, points float64, height func(int) Size) Node {
	return Scroll{NodeBase: NodeBase{ID: "view", W: Grow(1), H: Grow(1)}, OffsetY: offset, OffsetPoints: points,
		Child: Col{NodeBase: NodeBase{ID: "content", W: Grow(1)}, Children: []Node{p.header()},
			Rows: &Rows{Count: p.count(), Height: height, Row: p.row}}}
}

// oneLine is a height for every row, for a page without wrapped text.
func oneLine(int) Size { return Fixed(1) }

// plain is the page with every entry in the tree.
func (p longPage) plain(offset int, points float64) Node {
	return Scroll{NodeBase: NodeBase{ID: "view", W: Grow(1), H: Grow(1)}, OffsetY: offset, OffsetPoints: points,
		Child: Col{NodeBase: NodeBase{ID: "content", W: Grow(1)}, Children: append([]Node{p.header()}, p.rows()...)}}
}

// BenchmarkLongScroll is a frame of a long scrolled page, a third of the
// way down: building its tree as View does, and laying it out and painting
// it, in 120×40 cells and in points. plain has every row in Children; rows
// has them in Rows, a sixth of them of unknown height; known, none.
func BenchmarkLongScroll(b *testing.B) {
	m := scaledMetric(1).Metrics
	for _, rows := range []int{700, 10_000} {
		p := pageOf(rows)
		for _, tree := range []struct {
			name  string
			build func() Node
		}{
			{"plain", func() Node { return p.plain(rows/3, 5) }},
			{"rows", func() Node { return p.lazy(rows/3, 5, p.height) }},
			{"known", func() Node { return p.lazy(rows/3, 5, oneLine) }},
		} {
			b.Run(fmt.Sprintf("cells/%s/%d", tree.name, rows), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					Compose(tree.build(), 120, 40)
				}
			})
			b.Run(fmt.Sprintf("scene/%s/%d", tree.name, rows), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					LayoutScene(tree.build(), 900, 680, m)
				}
			})
		}
	}
}
