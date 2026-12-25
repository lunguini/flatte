package window

import (
	"math/rand"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// runeWidth measures one point per rune.
func runeWidth(s string) float64 { return float64(utf8.RuneCountInString(s)) }

func TestWrapWords(t *testing.T) {
	for _, c := range []struct {
		text  string
		width float64
		want  string
	}{
		{"the quick brown fox", 9, "the quick|brown fox"},
		{"the quick brown fox", 100, "the quick brown fox"},
		{"abcdefghij kl", 4, "abcd|efgh|ij|kl"},   // a word wider than the line breaks
		{"one\n\ntwo three", 5, "one||two|three"}, // newlines and empty lines kept
		{"a  b", 4, "a  b"},                       // runs of spaces stay inside a line that fits
		{"", 5, ""},
		{"word", 0, "word"}, // no width: unwrapped
	} {
		got := strings.Join(wrapWords(c.text, c.width, runeWidth), "|")
		if got != c.want {
			t.Errorf("wrapWords(%q, %v) = %q, want %q", c.text, c.width, got, c.want)
		}
	}
}

func TestWrapWordsNeverExceedsTheWidth(t *testing.T) {
	text := "lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod tempor incididunt"
	for w := 1.0; w < 30; w++ {
		for _, line := range wrapWords(text, w, runeWidth) {
			if runeWidth(line) > w {
				t.Fatalf("width %v: line %q is %v wide", w, line, runeWidth(line))
			}
		}
	}
}

// wrapByWord is wrapping word by word, measuring the line again for each:
// what wrapSpans must give, in fewer measures.
func wrapByWord(text string, width float64, measure func(a, b int) float64) (lines []span) {
	at := 0
	for _, para := range strings.Split(text, "\n") {
		end := at + len(para)
		line := span{at, at}
		for w := at; ; {
			we := end
			if sp := strings.IndexByte(text[w:end], ' '); sp >= 0 {
				we = w + sp
			}
			if measure(line.start, we) <= width {
				line.end = we
			} else {
				if w > at {
					lines = append(lines, line)
				}
				for measure(w, we) > width {
					cut := w
					for i := w; i < we; {
						_, n := utf8.DecodeRuneInString(text[i:we])
						if i > w && measure(w, i+n) > width {
							break
						}
						i += n
						cut = i
					}
					lines = append(lines, span{w, cut})
					w = cut
				}
				line = span{w, we}
			}
			if we == end {
				lines = append(lines, line)
				break
			}
			w = we + 1
		}
		at = end + 1
	}
	return lines
}

func TestWrapIsTheSameAsWordByWord(t *testing.T) {
	rnd := rand.New(rand.NewSource(1))
	uneven := func(text string) func(a, b int) float64 { // i and l narrow, m and é wide
		return func(a, b int) float64 {
			w := 0.0
			for _, r := range text[a:b] {
				switch r {
				case 'i', 'l', ' ':
					w += 0.4
				case 'm', 'é':
					w += 2.1
				default:
					w++
				}
			}
			return w
		}
	}
	for range 20000 {
		var b strings.Builder
		for range rnd.Intn(60) {
			b.WriteString([]string{"a", "b", "i", "l", "m", "é", " ", " ", "\n", "word", "  ", "illi", "mmm"}[rnd.Intn(13)])
		}
		text, width := b.String(), rnd.Float64()*30+0.1
		m := uneven(text)
		if got, want := wrapSpans(text, width, m), wrapByWord(text, width, m); !slices.Equal(got, want) {
			t.Fatalf("%q at %v: %v, want %v", text, width, got, want)
		}
	}
}

// Wrapping measures a line about where it ends, not once for each word: a
// text that fits is one measure, a paragraph a few for each line.
func TestWrapMeasuresFewTimes(t *testing.T) {
	text := strings.Repeat("several words of a description ", 12)
	for _, c := range []struct {
		width float64
		most  int
	}{{1000, 1}, {60, 25}} {
		n := 0
		lines := wrapSpans(text, c.width, func(a, b int) float64 { n++; return runeWidth(text[a:b]) })
		if n > c.most {
			t.Errorf("%d measures for %d lines at %v, want at most %d", n, len(lines), c.width, c.most)
		}
	}
}
