//go:build giode_html && js && !giode_nogofont

package fonts

import (
	"gioui.org/font"
	"gioui.org/font/gofont"
)

const goFonts = true

// HTML text uses CSS fonts. Only raw Gio surfaces need an embedded fallback.
func defaultCollection() []font.FontFace { return gofont.Regular() }
