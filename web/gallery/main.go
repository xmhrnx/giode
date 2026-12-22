// Command gallery runs the demo selected by the gallery URL.
package main

import (
	"log"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/web"
)

func main() {
	demos := map[string]func() func() giode.Element{
		"dialog":       dialogView,
		"filters":      filtersView,
		"breakdown":    breakdownView,
		"themes":       themesView,
		"autocomplete": autocompleteView,
		"datagrid":     datagridView,
	}
	demo := demos[strings.TrimPrefix(web.Hash(), "#")]
	if demo == nil {
		demo = dialogView
	}
	app := giode.New(giode.Config{Title: "Live Giode component"})
	if err := app.Run(demo()); err != nil {
		log.Fatal(err)
	}
}
