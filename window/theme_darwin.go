package window

import (
	"image/color"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

// theme is a Theme in drawing terms. Roles and Boxes map onto it; explicit
// colors in a TextStyle or Box override it.
type theme struct {
	// surface is the raised fill of an overlay's box; selection highlights
	// a Selected box; track is a Meter's unfilled bar (its fill defaults to
	// the caret's accent).
	bg, surface, text, subtle, title, border, field, caret, marked, selection, track rgba
	// family and mono are font families ("": the system's); body and
	// titleSize are point sizes; spacing is a line's height over its font's
	// (a CSS line-height: text is centered in the line); radius is a plain
	// border's corner radius (negative: square).
	family, mono                     string
	body, titleSize, spacing, radius float64
	// monoSize is the cell grid's (code's) size.
	monoSize float64
	// termFamily and termSize are the terminal face's font ("": mono's)
	// and termLine its line height (0: the pitch at termSize).
	termFamily         string
	termSize, termLine float64
	controlHeight      float64
	// step is one Pad or Gap and insets the default component insets, in
	// points (Theme.spacing).
	step       float64
	insets     layout.Insets
	sizes      ds.Sizes
	appearance flatte.Appearance
	// ansi is the palette cell grids draw ANSI colors 0–15 in.
	ansi [16]color.Color
	// pal and ts are the design palette and type scale layout's newer
	// roles resolve in (layout.TextStyle.Look).
	pal *ds.Palette
	ts  ds.TypeScale
	// lk is the control recipe: radii, washes, focus (Theme.look).
	lk look
	// glassFloor is the least opacity bg is laid over a translucent
	// window's blur at (glassFloor in glass.go).
	glassFloor float64
}

// fill is th's color for a Box.Fill role, and whether the role has one.
func (th theme) fill(f layout.Fill) (rgba, bool) {
	if c, ok := layout.FillColor(th.pal, f); ok {
		return rgbaOf(c), true
	}
	return rgba{}, false
}

func newTheme(t Theme) theme {
	t = t.over(Dark())
	step, insets, sizes := t.spacing()
	return theme{
		bg: rgbaOf(t.Background), surface: rgbaOf(t.Surface),
		text: rgbaOf(t.Text), subtle: rgbaOf(t.Subtle), title: rgbaOf(t.Title),
		border: rgbaOf(t.Border), field: rgbaOf(t.Field),
		caret: rgbaOf(t.Accent), marked: rgbaOf(t.Accent), selection: rgbaOf(t.Selection),
		track:  rgbaOf(t.Track),
		family: t.Font, mono: t.MonoFont,
		body: t.FontSize, titleSize: t.TitleSize, spacing: t.LineSpacing, radius: t.Radius,
		monoSize:   t.monoSize(),
		termFamily: t.TerminalFont, termSize: t.terminalSize(), termLine: t.terminalLine(),
		controlHeight: t.ControlHeight,
		step:          step, insets: insets, sizes: sizes,
		appearance: t.appearance(),
		ansi:       t.ANSI,
		pal:        t.palette(), ts: t.typeScale(),
		lk:         t.look(),
		glassFloor: glassFloor(color.NRGBAModel.Convert(t.Background).(color.NRGBA), t.palette()),
	}
}

// darkTheme is the default theme, and the one tests draw with.
var darkTheme = newTheme(Dark())

// Spacing and stroke sizes in points.
const (
	// CGLineCap and CGLineJoin values.
	cgLineCapButt   = 0
	cgLineCapRound  = 1
	cgLineJoinMiter = 0
	cgLineJoinRound = 1
	// NSFontWeightSemibold and NSFontWeightBold.
	nsFontWeightSemibold = 0.3
	nsFontWeightBold     = 0.4
)

// radiusOf is a border kind's corner radius: Normal is slightly rounded,
// Rounded twice as round.
func (th theme) radiusOf(k layout.BorderKind) float64 {
	switch {
	case th.radius < 0:
		return 0
	case k == layout.BorderNormal:
		return th.radius
	}
	return 2 * th.radius
}

// metrics is the layout metric for darkTheme's type.
func metrics() layout.Metrics { return darkTheme.metrics() }

// metrics is the layout metric for th's fonts on this machine: columns are
// the fixed-pitch advance and lines the body font's pitch, both at the
// code size; a step is 8pt. Box borders are strokes, not layout insets.
func (th theme) metrics() layout.Metrics {
	zero := shape("0", th.font(fontKey{mono: true}))
	defer zero.release()
	term := shape("0", th.font(th.faceFont(layout.FaceTerminal)))
	defer term.release()
	termLine := th.termLine
	if termLine <= 0 {
		termLine = th.font(fontKey{size: th.termSize}).pitch()
	}
	return layout.Metrics{
		Faces:          map[layout.Face]layout.CellSize{layout.FaceTerminal: {Column: term.width, Line: termLine}},
		DefaultPadding: true,
		ControlHeight:  th.controlHeight,
		Column:         zero.width,
		Line:           th.font(fontKey{size: th.monoSize}).pitch(),
		Step:           th.step,
		Insets:         th.insets,
		Sizes:          th.sizes,
		Border:         0, // the GUI stroke overlays Rect and takes no layout space
		MeasureText: func(text string, style layout.TextStyle, maxWidth float64) (float64, float64) {
			f := th.styleFont(style)
			lines := wrapWords(text, maxWidth, f.width)
			w := 0.0
			for _, s := range lines {
				w = max(w, f.width(s))
			}
			return w, float64(len(lines)) * f.pitch()
		},
		MeasureRuns: func(runs []layout.Run, maxWidth float64) (float64, float64) {
			rt := th.richText(runs)
			w, h := 0.0, 0.0
			for _, sp := range rt.lines(maxWidth) {
				w = max(w, rt.width(sp.start, sp.end))
				h += rt.metrics(sp).pitch
			}
			return w, h
		},
		RunRects:     th.runRects,
		MeasureProse: th.measureProse,
	}
}
