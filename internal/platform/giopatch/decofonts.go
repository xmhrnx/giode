//go:build giode_gio12 && giode_nogofont

package giopatch

import (
	"gioui.org/app"
	"gioui.org/font"
)

// SetDecorationFonts sets the fonts of the title bar Gio draws where the
// system has none, in apps built without the Go fonts. Windows opened
// later use what fonts returns then; the system's when it returns none.
func SetDecorationFonts(fonts func() []font.FontFace) { app.GiodeDecorationFonts = fonts }
