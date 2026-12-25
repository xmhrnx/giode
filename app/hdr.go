package app

import "github.com/xmhrnx/giode/v2/internal/platform/giopatch"

// SetHDR asks for a window surface that shows more than SDR white, for HDR
// video in Config.Underlay, or for the usual one again. Leave it off
// otherwise: the surface takes twice the memory and bandwidth.
//
// The next frame switches. A surface's format is fixed, so its GPU context
// is made again: Config.UnderlayRelease runs for the old one, and Underlay
// in the new one, in the same frame. GPUTarget.HDR tells Underlay which
// surface it got, and its other fields how to fill it.
//
// It works with either renderer on Windows (Direct3D 11, or OpenGL through
// ANGLE) and macOS (Metal, OpenGL), with Metal on iOS 16 on, and with
// OpenGL ES on Android 15 on and on Wayland with a compositor that manages
// color. Anywhere else, or where the system refuses, the window keeps its
// surface and GPUTarget.HDR stays false. It needs an up to date giode CLI,
// whose Gio patches add the giode_gio11 tag. It's safe to call from any
// goroutine.
func (a *App) SetHDR(on bool) {
	if a.window == nil {
		return
	}
	if !giopatch.SetHDR(a.window, on) {
		if on {
			a.logf(LogLevelWarning, "giode: SetHDR needs newer Gio patches: build and run the app with an up to date giode CLI (giode upgrade)")
		}
		return
	}
	a.invalidate()
}
