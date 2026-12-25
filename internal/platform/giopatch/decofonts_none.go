//go:build !(giode_gio12 && giode_nogofont)

package giopatch

import "gioui.org/font"

// SetDecorationFonts does nothing: Gio's title bar uses Go Regular.
func SetDecorationFonts(func() []font.FontFace) {}
