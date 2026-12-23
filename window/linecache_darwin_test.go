package window

import (
	"fmt"
	"testing"
)

// Every value leaving the cache, by a generation turning or by being
// replaced, is dropped once; values still in it are not dropped.
func TestTwoGenDropsEachEvictedValueOnce(t *testing.T) {
	dropped := map[int]int{}
	c := &twoGen[int]{limit: 2, drop: func(v int) { dropped[v]++ }}
	k := func(s string) widthKey { return widthKey{font: 1, text: s} }
	c.put(k("a"), 1)
	c.put(k("b"), 2)
	c.put(k("c"), 3) // a and b now the previous generation
	if v, ok := c.get(k("a")); !ok || v != 1 {
		t.Fatal("a lost")
	}
	c.put(k("c"), 30) // replaces 3
	c.put(k("d"), 4)  // turns: b leaves
	c.put(k("e"), 5)
	c.put(k("f"), 6) // turns again
	present := map[int]bool{}
	for _, s := range []string{"a", "b", "c", "d", "e", "f"} {
		if v, ok := c.get(k(s)); ok {
			present[v] = true
		}
	}
	for v := range 7 {
		if v == 0 {
			continue
		}
		all := []int{v}
		if v == 3 {
			all = append(all, 30)
		}
		for _, v := range all {
			switch {
			case present[v] && dropped[v] > 0:
				t.Errorf("%d dropped while cached", v)
			case !present[v] && dropped[v] != 1:
				t.Errorf("%d gone, dropped %d times", v, dropped[v])
			}
		}
	}
}

// A line is shaped once per font and text: later shapes share it, and the
// cache keeps one reference of its own.
func TestShapeReusesCachedLines(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	f := fontFor(fontKey{})
	text := fmt.Sprintf("line cache probe %p", t)
	n := linesShaped.Load()
	a := shape(text, f)
	b := shape(text, f)
	if got := linesShaped.Load() - n; got != 1 {
		t.Fatalf("shaped %d lines, want 1", got)
	}
	if a.ref != b.ref || a.width != b.width {
		t.Fatalf("second shape %+v, first %+v", b, a)
	}
	a.release()
	b.release()
	if rc := cfGetRetainCount(a.ref); rc != 1 {
		t.Fatalf("retain count %d after the callers released, want the cache's 1", rc)
	}
	if other := shape(text, fontFor(fontKey{bold: true})); other.ref == a.ref {
		t.Fatal("another font shared the line")
	} else {
		other.release()
	}
}

// Lines leaving the cache are released: the cache holds at most two
// generations of them.
func TestShapeCacheReleasesEvictedLines(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	saved := shapedLines
	shapedLines = newLineCache(4)
	defer func() { shapedLines = saved }()
	live := cachedLines.Load()
	f := fontFor(fontKey{})
	for i := range 50 {
		shape(fmt.Sprintf("evict %d", i), f).release()
	}
	if held := cachedLines.Load() - live; held > 8 || held < 1 {
		t.Fatalf("cache holds %d lines, want 1..8", held)
	}
}
