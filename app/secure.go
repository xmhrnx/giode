package app

import (
	"gioui.org/app"

	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/internal/platform/secure"
)

// SetSecureWindow keeps the app's windows, portal windows included, out
// of screenshots, screen recordings and screen sharing, or lets them
// back in, as Config.SecureWindow does at start: while a password, a
// message or an account is on screen, say. Safe to call from any
// goroutine; the windows change shortly after it returns. Linux and
// the web can't do it.
func (a *App) SetSecureWindow(on bool) {
	if a.secure.Swap(on) == on || !secure.Supported {
		return
	}
	secure.Set(a.host(), on)
	for _, p := range a.Portals() {
		if p.nativeView.Load() != 0 {
			secure.Set(portalHost{p}, on)
		}
	}
}

// SecureWindow reports whether the windows are kept out of captures, by
// Config.SecureWindow or SetSecureWindow (whether or not the platform
// can do it).
func (a *App) SecureWindow() bool {
	return a.secure.Load()
}

// ScreenCaptured reports whether the screen is being recorded, mirrored
// or shared through AirPlay right now (iOS; false elsewhere): see
// Config.OnCaptureChange.
func (a *App) ScreenCaptured() bool {
	return secure.Captured()
}

// secureView keeps a new view out of captures: Android makes a new
// window when the activity is recreated, iOS and the desktops a view
// whenever the window is created.
func (a *App) secureView(h platform.Host, ev app.ViewEvent) {
	if ev.Valid() && a.secure.Load() && secure.Supported {
		secure.Set(h, true)
	}
}

// watchCapture starts reporting screen capture to ScreenCaptured and
// Config.OnCaptureChange (iOS).
func (a *App) watchCapture() {
	secure.WatchCapture(func(captured bool) {
		if f := a.cfg.OnCaptureChange; f != nil {
			a.Post(func() { f(captured) })
		}
	})
}
