//go:build !(giode_html && js) && !giode_nogofont

package fonts

import (
	"gioui.org/font"

	"github.com/xmhrnx/giode/v2/internal/gofonts"
)

const goFonts = true

func defaultCollection() []font.FontFace { return gofonts.Collection() }
