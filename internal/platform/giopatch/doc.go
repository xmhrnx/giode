// Package giopatch connects giode to the Gio patches the giode CLI
// builds with (the giode_gio* build tags): the window's first color,
// the keyboard's return key, AutoFill hints.
package giopatch

import "errors"

// ErrInjectUnpatched is Inject's error without giode's Gio patches.
var ErrInjectUnpatched = errors.New("ui_pointer and ui_key need giode's Gio patches: build and run the app with an up to date giode CLI (giode upgrade, giode run)")

// ErrUnderlayUnpatched is SetUnderlay's error without giode's Gio patches.
var ErrUnderlayUnpatched = errors.New("giode: Config.Underlay and Config.Renderer need giode's Gio patches: build and run the app with giode build and giode run (which build against them with the giode_gio tag)")

// Surface describes a window's surface and its display.
type Surface struct {
	HDR bool
	// ColorSpace is 0 for sRGB, 1 for extended linear sRGB with 1.0 at
	// SDR white, 2 for scRGB.
	ColorSpace int
	// SDRWhite and PeakBrightness are in cd/m², 0 when unknown.
	SDRWhite, PeakBrightness float32
}
