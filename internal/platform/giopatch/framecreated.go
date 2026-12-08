//go:build giode_gio9 && windows

package giopatch

import "gioui.org/app"

// OnWindowCreated sets f, run on a new window's thread once Windows has
// created it and before it's first shown, to style its frame. It needs
// the giode CLI's Gio patches (revision 25 on); it reports whether they
// are there.
func OnWindowCreated(f func(w *app.Window, hwnd uintptr)) bool {
	app.GiodeSetWindowCreated(f)
	return true
}
