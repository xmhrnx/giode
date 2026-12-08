//go:build !giode_gio10

package giopatch

import (
	"image/color"

	"gioui.org/app"
)

// SetClearColor needs the giode CLI's Gio patches; plain Gio clears
// every frame to opaque white.
func SetClearColor(*app.Window, color.NRGBA) bool { return false }
