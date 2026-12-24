package layout

import (
	"math/rand/v2"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Every character plainCells counts is one cell to the terminal, alone and
// beside any other, and text it sizes measures the same styled.
func TestPlainCellsMatchesTheStyledSize(t *testing.T) {
	var plain []rune
	for r := rune(0); r <= 0x3000; r++ {
		if _, _, ok := plainCells(string(r)); ok && r != '\n' {
			plain = append(plain, r)
			if w := ansi.StringWidth(string(r)); w != 1 {
				t.Errorf("%U is %d cells", r, w)
			}
		}
	}
	rng := rand.New(rand.NewPCG(1, 2))
	styles := []TextStyle{{}, {Bold: true}, {Underline: true}, {Strikethrough: true, Color: ColorDanger}, {Role: TextCaption}, {Role: TextMeta}, {Role: TextTitle}}
	text := func(odd bool) string {
		out := make([]rune, rng.IntN(12))
		for i := range out {
			out[i] = plain[rng.IntN(len(plain))]
			if rng.IntN(9) == 0 {
				out[i] = '\n'
			}
			if odd && rng.IntN(6) == 0 {
				out[i] = []rune("\t\r\u0301\u200d🙂日\ufe0f\u00ad\x1b")[rng.IntN(9)]
			}
		}
		return string(out)
	}
	for i := range 20_000 {
		l := Label{Text: text(i%3 == 0), Style: styles[rng.IntN(len(styles))]}
		if i%2 == 0 {
			l.Runs = []Run{{Text: text(i%3 == 0), Style: styles[rng.IntN(len(styles))]}, {Text: text(false)}, {Text: text(i%5 == 0), Style: styles[rng.IntN(len(styles))]}}
		}
		w, h := l.cellSize()
		if ww, wh := measureString(l.styled(l.plain())); w != ww || h != wh {
			t.Fatalf("%+q %v runs %+v: %dx%d, styled %dx%d", l.Text, l.Style, l.Runs, w, h, ww, wh)
		}
	}
}
