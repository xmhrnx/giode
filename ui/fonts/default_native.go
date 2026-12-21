//go:build !giode_html || !js

package fonts

import (
	"gioui.org/font"
	"gioui.org/font/gofont"
)

// HTML text uses CSS fonts. Only raw Gio surfaces need an embedded fallback.
func defaultCollection() []font.FontFace { return gofont.Collection() }
