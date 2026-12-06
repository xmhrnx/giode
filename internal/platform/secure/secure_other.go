//go:build !windows && !android && !darwin

package secure

import "github.com/xmhrnx/giode/v2/internal/platform"

// Supported reports whether windows can be kept out of captures: Linux
// and the web have no way to do it.
const Supported = false

// Set does nothing: see Supported.
func Set(h platform.Host, on bool) {}

// WatchCapture is iOS's: nothing here reports capture.
func WatchCapture(f func(captured bool)) {}

// Captured is iOS's: false.
func Captured() bool { return false }
