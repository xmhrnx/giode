// Package macos provides platform-specific Giode controls.
package macos

import (
	"github.com/xmhrnx/giode/v2/native"
	"github.com/xmhrnx/giode/v2/ui"
)

// SearchField uses the native macos backend and the configured fallback elsewhere.
func SearchField(placeholder string, st ...ui.Styles) *native.Control[string] {
	return native.SearchField(placeholder, st...).OnPlatform("darwin")
}
