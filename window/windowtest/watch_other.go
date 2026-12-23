//go:build !darwin || wasm

package windowtest

// watch sees nothing off macOS: no host there touches the desktop.
func watch() func() (marks []string, blind bool) {
	return func() ([]string, bool) { return nil, false }
}
