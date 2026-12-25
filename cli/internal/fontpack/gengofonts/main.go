// Command gengofonts packs the Go fonts for internal/gofonts.
package main

import (
	"log"
	"os"
	"path/filepath"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomediumitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/gofont/gosmallcaps"
	"golang.org/x/image/font/gofont/gosmallcapsitalic"

	"github.com/xmhrnx/giode/v2/cli/internal/fontpack"
)

func main() {
	for name, ttf := range map[string][]byte{
		"Go-Italic":           goitalic.TTF,
		"Go-Bold":             gobold.TTF,
		"Go-Bold-Italic":      gobolditalic.TTF,
		"Go-Medium":           gomedium.TTF,
		"Go-Medium-Italic":    gomediumitalic.TTF,
		"Go-Mono":             gomono.TTF,
		"Go-Mono-Bold":        gomonobold.TTF,
		"Go-Mono-Bold-Italic": gomonobolditalic.TTF,
		"Go-Mono-Italic":      gomonoitalic.TTF,
		"Go-Smallcaps":        gosmallcaps.TTF,
		"Go-Smallcaps-Italic": gosmallcapsitalic.TTF,
	} {
		res, err := fontpack.Pack(ttf, nil)
		if err != nil {
			log.Fatalf("%s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(os.Args[1], name+".woff"), res.Data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
