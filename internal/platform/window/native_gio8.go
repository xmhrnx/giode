//go:build linux && !android && giode_gio8

package window

import (
	"os"

	"gioui.org/app"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

// Built against giode's Gio patches (giode build): Wayland windows hide,
// raise and can be transparent.

// Init sets the window up before it opens: its transparency.
func Init(transparent bool) { app.GiodeSetTransparent(transparent) }

// waylandSetHidden hides or shows a Wayland window, on the UI goroutine.
func waylandSetHidden(h platform.Host, hide bool) bool {
	if !isWayland(h.NativeView()) {
		return false
	}
	h.Post(func() { h.Window().GiodeSetHidden(hide) })
	return true
}

// waylandActivate raises and focuses a Wayland window with
// xdg-activation, the first time with the token the app was launched
// with; on the UI goroutine.
func waylandActivate(h platform.Host) bool {
	if !isWayland(h.NativeView()) {
		return false
	}
	token := os.Getenv("XDG_ACTIVATION_TOKEN")
	os.Unsetenv("XDG_ACTIVATION_TOKEN")
	return h.Window().GiodeActivate(token)
}
