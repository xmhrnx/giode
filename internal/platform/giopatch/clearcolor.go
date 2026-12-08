//go:build giode_gio10

package giopatch

import (
	"image/color"

	"gioui.org/app"
)

// SetClearColor sets the color w's frames are cleared to before the UI
// is drawn, where Gio clears to opaque white. It needs the giode CLI's
// Gio patches (revision 26 on); it reports whether they are there.
func SetClearColor(w *app.Window, c color.NRGBA) bool {
	w.GiodeSetClearColor(c)
	return true
}
