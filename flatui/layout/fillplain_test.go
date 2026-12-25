package layout

import (
	"fmt"
	"strings"
	"testing"
)

var plainContents = []string{
	"", "\n", "one", "one\ntwo\n", "a line that is longer than the box is wide", "trailing   ", "   ", "ends-at-hyphen-x y",
	"\x1b[1mbold\x1b[m plain \x1b[38;2;1;2;3mcolor\x1b[0m", "\x1b[1mopen\nstill\x1b[m", "\x1b[4:3mcurly\x1b[m\n\x1b[48;5;4m  \x1b[mx",
	"\x1b[1mtruncated far beyond the box\x1b[m", "tab\there", "cr\r\nlf", "\x1b]8;;https://example.com\x07link\x1b]8;;\x07",
	"世界 wide 世界世界", "e\u0301 combining", "👩‍👩‍👧 family", "\u00a0nbsp\u00a0word", "bad \xff byte", "c1 \u009b31m", "soft\u00adhyphen", "zero\u200bwidth",
	"\x1b[0;1mreset then bold", "\x1b", "\x1b[", "\x1b[2Jclear",
}

func checkFill(t *testing.T, content string, w, h int) {
	t.Helper()
	r := Rect{W: w, H: h}
	if got, want := fillBox(content, r, sides{}, Box{}), fillStyled(content, r, sides{}, Box{}); got != want {
		t.Errorf("%q in %dx%d:\n got %q\nwant %q", content, w, h, got, want)
	}
}

// Content without chrome is filled byte for byte as Lip Gloss fills it.
func TestFillPlainIsWhatLipGlossMakes(t *testing.T) {
	for _, content := range plainContents {
		for _, w := range []int{1, 2, 5, 9, 12, 80} {
			for _, h := range []int{1, 2, 4} {
				checkFill(t, content, w, h)
			}
		}
	}
}

func FuzzFillPlain(f *testing.F) {
	for i, content := range plainContents {
		f.Add(content, uint8(i*3+1), uint8(i%4+1))
	}
	f.Fuzz(func(t *testing.T, content string, w, h uint8) {
		checkFill(t, content, int(w%40)+1, int(h%5)+1)
	})
}

// A page of colored code costs a frame its text once, not a parse of every
// byte of it.
func TestFillPlainAllocations(t *testing.T) {
	var lines []string
	for i := range 60 {
		lines = append(lines, fmt.Sprintf("\x1b[38;2;1;2;3mfunc\x1b[m f%d(\x1b[1mx\x1b[m int) {", i))
	}
	content := strings.Join(lines, "\n")
	r := Rect{W: 120, H: 60}
	if n := testing.AllocsPerRun(20, func() { fillBox(content, r, sides{}, Box{}) }); n > 3 {
		t.Errorf("%v allocations", n)
	}
}

func BenchmarkFillPage(b *testing.B) {
	content := strings.Repeat("\x1b[38;2;1;2;3mfunc\x1b[m name(\x1b[1mx\x1b[m int) {\n", 59)
	b.ReportAllocs()
	for b.Loop() {
		fillBox(content, Rect{W: 160, H: 60}, sides{}, Box{})
	}
}
