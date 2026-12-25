package window

import (
	"sort"
	"strings"
)

// wrapWords breaks text into lines no wider than width under measure:
// greedily by words at spaces, a word wider than the width broken by runes,
// and "\n" always a break. width <= 0 only splits at "\n". MeasureText and
// the painter both use it, so measured and drawn lines cannot differ.
func wrapWords(text string, width float64, measure func(string) float64) []string {
	spans := wrapSpans(text, width, func(a, b int) float64 { return measure(text[a:b]) })
	lines := make([]string, len(spans))
	for i, sp := range spans {
		lines[i] = text[sp.start:sp.end]
	}
	return lines
}

// span is the bytes start..end of a text.
type span struct{ start, end int }

// wrapSpans is wrapWords by byte offsets, measuring text[a:b] as
// measure(a, b), for text whose width is not one font's (rich text).
func wrapSpans(text string, width float64, measure func(a, b int) float64) []span {
	var lines []span
	for at := 0; ; {
		end := strings.IndexByte(text[at:], '\n')
		if end < 0 {
			end = len(text)
		} else {
			end += at
		}
		lines = wrapPara(lines, text, at, end, width, measure)
		if end == len(text) {
			return lines
		}
		at = end + 1
	}
}

// wrapPara appends the lines of the paragraph text[at:end].
func wrapPara(lines []span, text string, at, end int, width float64, measure func(a, b int) float64) []span {
	if width <= 0 {
		return append(lines, span{at, end})
	}
	pace := 0.0 // the last line measured's width per byte
	for start := at; ; {
		cut, ok := lastWord(text, start, end, width, measure, &pace)
		if !ok { // its first word is too wide: broken
			cut = fit(text, start, cut, width, measure)
			lines = append(lines, span{start, cut})
			start = cut
			continue
		}
		lines = append(lines, span{start, cut})
		if cut == end {
			return lines
		}
		start = cut + 1
	}
}

// firstLook is how many bytes of a paragraph are measured first, when it is
// not known yet how many fit a line.
const firstLook = 400

// lastWord is the end of the last word of text[start:end] that fits width
// on a line from start; when not even the first does, ok is false and it is
// the first word's end. A measure shapes text, some 20 µs, so it looks where
// the line should end by pace (a width per byte, kept from line to line) and
// around it, rather than measuring the line again for each word: a line is as
// a rule two measures, a text that fits one.
func lastWord(text string, start, end int, width float64, measure func(a, b int) float64, pace *float64) (cut int, ok bool) {
	// The end of the word that byte i is in or, on a space, ends before.
	wordEnd := func(i int) int {
		if sp := strings.IndexByte(text[i:end], ' '); sp >= 0 {
			return i + sp
		}
		return end
	}
	first := wordEnd(start)
	fits, over := -1, -1 // the last end known to fit, the first known not to
	next := end
	if *pace > 0 {
		next = start + int(width / *pace)
	} else if end-start > firstLook {
		next = start + firstLook
	}
	for {
		// The word end nearest next between the two known.
		c := first
		if next > first {
			c = end
			if next < end {
				c = wordEnd(next)
			}
		}
		if over >= 0 && c >= over { // the last before over
			c = first
			if sp := strings.LastIndexByte(text[first:over], ' '); sp >= 0 {
				c = first + sp
			}
		}
		if fits >= 0 && c <= fits {
			if c = wordEnd(fits + 1); c == over {
				return fits, true
			}
		}
		w := measure(start, c)
		if w > 0 && c > start {
			*pace = w / float64(c-start)
		}
		if w <= width {
			if fits = c; c == end {
				return fits, true
			}
		} else if over = c; c == first {
			return first, false
		}
		switch {
		case fits >= 0 && over < 0:
			next = max(start+int(width / *pace), fits+1)
		case fits < 0:
			next = start + int(width / *pace)
		default:
			next = min(max(start+int(width / *pace), fits+1), over-1)
		}
	}
}

// fit is the end of the longest run of whole runes of text[a:b] from a (at
// least one rune) no wider than width.
func fit(text string, a, b int, width float64, measure func(a, b int) float64) int {
	ends := make([]int, 0, b-a)
	for i := range text[a:b] {
		if i > 0 {
			ends = append(ends, a+i)
		}
	}
	ends = append(ends, b)
	n := sort.Search(len(ends), func(i int) bool { return measure(a, ends[i]) > width })
	return ends[max(n-1, 0)]
}
