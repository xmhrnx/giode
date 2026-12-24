//go:build giode_gio11

package giopatch

import "gioui.org/app"

// SetHDR asks for an HDR surface for w, or the usual one again, from its
// next frame on. It reports whether giode's Gio patches can.
func SetHDR(w *app.Window, on bool) bool {
	w.GiodeSetHDR(on)
	return true
}

// SurfaceOf describes the surface t is for.
func SurfaceOf(t Target) Surface {
	return Surface{HDR: t.HDR, ColorSpace: t.ColorSpace, SDRWhite: t.SDRWhite, PeakBrightness: t.PeakBrightness}
}
