package window

import (
	"testing"

	"github.com/ebitengine/purego"
)

// needDisplay skips a test of display links or real windows when the
// machine has no active display: every one asleep or unplugged, or no
// window server to ask (a sandbox, a session without a login). AppKit then
// makes no display link and leaves windows' state as it was.
func needDisplay(t *testing.T) {
	t.Helper()
	cg, err := purego.Dlopen(frameworkCoreGraphics, purego.RTLD_GLOBAL|purego.RTLD_LAZY)
	if err != nil {
		t.Fatal(err)
	}
	var activeDisplays func(limit uint32, displays *uint32, count *uint32) int32
	purego.RegisterLibFunc(&activeDisplays, cg, "CGGetActiveDisplayList")
	var count uint32
	if code := activeDisplays(0, nil, &count); code != 0 || count == 0 {
		t.Skipf("no active display (CGGetActiveDisplayList: %d displays, error %d)", count, code)
	}
}
