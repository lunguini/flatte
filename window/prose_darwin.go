package window

import (
	"math"
	"unicode/utf8"

	"github.com/lunguini/flatte/flatui/layout"
)

// A grid's prose line (layout.Text.Prose) is set in the UI font at the
// code size times the line's scale; inline code in the code font at that
// size. measureProse measures runs exactly as cells draws them.

// proseFont is the font a prose line sets text in.
func (th theme) proseFont(bold, italic, code bool, scale float64) font {
	return th.font(fontKey{bold: bold, italic: italic, mono: code, size: th.monoSize * proseScale(scale)})
}

// proseScale is scale when it is a zoom (positive and finite), else 1.
func proseScale(s float64) float64 {
	if !(s > 0) || math.IsInf(s, 0) {
		return 1
	}
	return s
}

// measureProse is th's layout.ProseMeasure.
func (th theme) measureProse(runs []layout.Run, scale float64) []float64 {
	n := 0
	for _, r := range runs {
		n += len(r.Text)
	}
	out := make([]float64, 0, n+1)
	x := 0.0
	for _, r := range runs {
		offs := th.proseFont(r.Style.Bold, r.Style.Italic, r.Style.Role == layout.TextCode, scale).offsets(r.Text)
		for _, o := range offs[:len(offs)-1] {
			out = append(out, x+o)
		}
		x += offs[len(offs)-1]
	}
	return append(out, x)
}

var offsetsCache = &twoGen[[]float64]{limit: 2048}

// offsets is the x of each byte boundary of s set in f, from its start:
// len(s)+1 values, a byte inside a character at the character's start,
// the last s's width. Shaped once per font and text.
func (f font) offsets(s string) []float64 {
	k := widthKey{font: f.ref, kern: f.kern, text: s}
	if o, ok := offsetsCache.get(k); ok {
		return o
	}
	out := make([]float64, len(s)+1)
	if s != "" {
		l := shape(s, f)
		at := 0.0
		for i := range len(s) {
			if utf8.RuneStart(s[i]) {
				at = l.offset(s, i)
			}
			out[i] = at
		}
		out[len(s)] = l.width
		l.release()
		for i := 1; i < len(out); i++ { // a caret offset never runs back
			out[i] = max(out[i], out[i-1])
		}
	}
	offsetsCache.put(k, out)
	return out
}
