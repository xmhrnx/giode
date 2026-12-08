//go:build !(giode_gio9 && windows)

package giopatch

import "gioui.org/app"

// OnWindowCreated needs the giode CLI's Gio patches on Windows: without
// them a window's frame is styled once it's shown.
func OnWindowCreated(f func(w *app.Window, hwnd uintptr)) bool { return false }
