//go:build !giode_gio11

package giopatch

import "gioui.org/app"

// SetHDR needs the giode CLI's Gio patches, from revision 29 on.
func SetHDR(w *app.Window, on bool) bool { return false }

// SurfaceOf describes the surface t is for: the usual one.
func SurfaceOf(t Target) Surface { return Surface{} }
