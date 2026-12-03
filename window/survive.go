package window

import (
	"runtime/debug"

	"github.com/lunguini/flatte/internal/sessionaccess"
)

// survive runs f, a part of showing a frame that is the host's own work
// (laying the scene out, drawing it), on the UI thread. A panic in it goes
// to App.Panic as in ("Layout", "Draw") — once, until f runs cleanly again,
// so a frame that cannot draw does not report every repaint — and f's
// result is skipped; ok reports that f returned normally. Without
// App.Panic the panic goes on, as before.
func (h *host) survive(in string, f func()) (ok bool) {
	report := sessionaccess.PanicReporter(h.session)
	if report == nil {
		f()
		return true
	}
	defer func() {
		if r := recover(); r != nil {
			ok = false
			if !h.broken[in] {
				if h.broken == nil {
					h.broken = map[string]bool{}
				}
				h.broken[in] = true
				report(in, r, debug.Stack())
			}
		}
	}()
	f()
	delete(h.broken, in)
	return true
}

func (s *surface) survive(in string, f func()) bool { return s.h.survive(in, f) }
