// Package linux provides platform-specific Giode controls.
package linux

import (
	"time"

	"github.com/xmhrnx/giode/v2/native"
	"github.com/xmhrnx/giode/v2/ui"
)

// Calendar uses the native linux backend and the configured fallback elsewhere.
func Calendar(st ...ui.Styles) *native.Control[time.Time] {
	return native.Calendar(st...).OnPlatform("linux")
}
