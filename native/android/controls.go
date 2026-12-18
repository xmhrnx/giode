// Package android provides platform-specific Giode controls.
package android

import (
	"github.com/xmhrnx/giode/v2/native"
	"github.com/xmhrnx/giode/v2/ui"
)

// FloatingActionButton uses the native android backend and the configured fallback elsewhere.
func FloatingActionButton(label string, st ...ui.Styles) *native.Control[struct{}] {
	return native.FloatingActionButton(label, st...).OnPlatform("android")
}
