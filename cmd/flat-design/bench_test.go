package main

import (
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// BenchmarkComponentsTerminal is one Components-page frame in a 120×30
// terminal: the view built, then solved and composed.
func BenchmarkComponentsTerminal(b *testing.B) {
	s := NewState()
	s.page = pageComponents
	ctx := flatte.RenderContext{Width: 120, Height: 30}
	b.ReportAllocs()
	for b.Loop() {
		f := View(s, ctx)
		layout.SolveAndCompose(f.Root, ctx.Width, ctx.Height)
	}
}
