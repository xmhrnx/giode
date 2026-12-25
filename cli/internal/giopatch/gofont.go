package giopatch

// TagNoGoFont is the build tag of apps without the Go fonts
// (fonts.go = false in giode.toml).
const TagNoGoFont = "giode_nogofont"

// TagDecorationFonts is the build tag of builds against patches with
// GiodeDecorationFonts under TagNoGoFont (revision 32 on), for giode
// versions that use it.
const TagDecorationFonts = "giode_gio12"

// noGoFont lets apps leave out the Go fonts: Gio's window links Go
// Regular for the title bar it draws where the system has none.
var noGoFont = []patch{
	{file: "app/window.go", old: "	\"gioui.org/font/gofont\"\n", new: ""},
	{
		file: "app/window.go",
		old:  "	theme.Shaper = text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Regular()))",
		new:  "	theme.Shaper = giodeDecorationShaper()",
	},
	{file: "app/window.go", old: "	\"gioui.org/text\"\n", new: ""},
	{
		file: "app/giode_gofont.go",
		new: `// Added by giode's Gio patches: the font of Gio's title bar.

//go:build !giode_nogofont

package app

import (
	"gioui.org/font/gofont"
	"gioui.org/text"
)

func giodeDecorationShaper() *text.Shaper {
	return text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Regular()))
}
`,
	},
	{
		file: "app/giode_nogofont.go",
		new: `// Added by giode's Gio patches: the font of Gio's title bar, in apps
// without the Go fonts.

//go:build giode_nogofont

package app

import (
	"gioui.org/font"
	"gioui.org/text"
)

// GiodeDecorationFonts returns the app's fonts, if it has any.
var GiodeDecorationFonts func() []font.FontFace

func giodeDecorationShaper() *text.Shaper {
	if f := GiodeDecorationFonts; f != nil {
		if faces := f(); len(faces) > 0 {
			return text.NewShaper(text.NoSystemFonts(), text.WithCollection(faces))
		}
	}
	return text.NewShaper()
}
`,
	},
}
