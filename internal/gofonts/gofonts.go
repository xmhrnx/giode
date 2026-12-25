// Package gofonts has the Go fonts, compressed: a quarter of the size
// they have in gioui.org/font/gofont.
package gofonts

import (
	"embed"
	"fmt"
	"sync"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
)

//go:generate go run ../../cli/internal/fontpack/gengofonts .

//go:embed *.woff
var files embed.FS

// names are the files, in the order of gofont.Collection. It starts with
// Go Regular, which Gio's window links as it is, so it isn't here again.
var names = []string{
	"Go-Italic", "Go-Bold", "Go-Bold-Italic", "Go-Medium", "Go-Medium-Italic",
	"Go-Mono", "Go-Mono-Bold", "Go-Mono-Bold-Italic", "Go-Mono-Italic",
	"Go-Smallcaps", "Go-Smallcaps-Italic",
}

var (
	once       sync.Once
	collection []font.FontFace
)

// Collection returns all the Go fonts, as gofont.Collection does.
func Collection() []font.FontFace {
	once.Do(func() {
		faces := make([]font.FontFace, 1+len(names))
		var wg sync.WaitGroup
		for i, name := range names {
			wg.Go(func() {
				b, err := files.ReadFile(name + ".woff")
				if err != nil {
					panic(err)
				}
				parsed, err := opentype.ParseCollection(b)
				if err != nil {
					panic(fmt.Errorf("giode: font %s: %w", name, err))
				}
				faces[1+i] = parsed[0]
			})
		}
		faces[0] = gofont.Regular()[0]
		wg.Wait()
		collection = faces
	})
	return collection
}
