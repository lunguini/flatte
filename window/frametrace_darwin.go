package window

import (
	"fmt"
	"os"
	"time"
)

// frameTrace is set by FLAT_FRAME_TRACE=1: each step of a frame (input,
// request, display-link tick, render, draw) is printed to stderr with the
// time since the process started, in milliseconds, to find where a
// frame's latency goes.
var frameTrace = os.Getenv("FLAT_FRAME_TRACE") != ""

var traceStart = time.Now()

func ftrace(format string, args ...any) {
	if !frameTrace {
		return
	}
	fmt.Fprintf(os.Stderr, "[frame %9.3fms] %s\n", float64(time.Since(traceStart).Microseconds())/1000, fmt.Sprintf(format, args...))
}
