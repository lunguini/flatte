//go:build darwin && !wasm

package windowtest

import "github.com/lunguini/flatte/window/internal/appkit"

func watch() func() (marks []string, blind bool) {
	stop := appkit.WatchDesktop()
	return func() ([]string, bool) { return stop(), !appkit.WindowsObservable() }
}
