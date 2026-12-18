// Package ios provides platform-specific Giode controls.
package ios

import (
	"github.com/xmhrnx/giode/v2/native"
	"github.com/xmhrnx/giode/v2/ui"
)

// SegmentedControl uses the native ios backend and the configured fallback elsewhere.
func SegmentedControl(options []string, st ...ui.Styles) *native.Control[int] {
	return native.SegmentedControl(options, st...).OnPlatform("ios")
}
