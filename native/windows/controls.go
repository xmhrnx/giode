// Package windows provides platform-specific Giode controls.
package windows

import (
	"time"

	"github.com/xmhrnx/giode/v2/native"
	"github.com/xmhrnx/giode/v2/ui"
)

// Calendar uses the native windows backend and the configured fallback elsewhere.
func Calendar(st ...ui.Styles) *native.Control[time.Time] {
	return native.Calendar(st...).OnPlatform("windows")
}
