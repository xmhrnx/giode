//go:build giode_nogofont

package fonts

import "gioui.org/font"

// goFonts is false in apps built without the Go fonts (fonts.go = false
// in giode.toml). Text uses the app's own, else the system's.
const goFonts = false

func defaultCollection() []font.FontFace { return nil }
