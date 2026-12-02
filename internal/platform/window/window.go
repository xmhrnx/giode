// Package window places the app's window and sets its native chrome:
// position and screen, always on top, transparency and title bar
// buttons.
package window

import (
	"errors"
	"image"
)

// Rect is an area of the desktop in dp, as giode.Rect.
type Rect struct {
	X, Y, Width, Height float32
}

// Screen is the screen showing the window, as giode.Screen.
type Screen struct {
	Bounds, WorkArea Rect
	Scale            float32
}

// ErrNoWindowYet is returned for window placement before the window
// exists.
var ErrNoWindowYet = errors.New("giode: the window isn't shown yet")

// ErrFillsScreen means the window is the screen (Android, iOS, the
// web): the caller works the screen out from its frames.
var ErrFillsScreen = errors.New("giode: the window fills the screen")

// Hooks answer the window's delegate (macOS's, native_macos.m): whether a close
// is vetoed or hides the window instead, that it hid, and the Dock
// icon's click.
var Hooks struct {
	VetoClose, HideOnClose func() bool
	HiddenOnClose, Reopen  func()
	// MinimizeToTray reports whether minimizing hides the window
	// instead (Windows' window procedure).
	MinimizeToTray func() bool
	// GetObject answers UI Automation's WM_GETOBJECT for the window,
	// and WindowGone lets go of its providers (Windows).
	GetObject  func(hwnd, wparam, lparam uintptr) (uintptr, bool)
	WindowGone func(hwnd uintptr)
	// FirstMouse reports whether a click at p (pixels, from the top
	// left) in the window whose view is view acts while the window
	// isn't in front (macOS), rather than only bringing it forward.
	FirstMouse func(view uintptr, p image.Point) bool
	// CaptionAt reports whether p (client pixels) in the window hwnd is
	// on its title bar, for a window whose content runs under it
	// (Windows' WM_NCHITTEST).
	CaptionAt func(hwnd uintptr, p image.Point) bool
}
