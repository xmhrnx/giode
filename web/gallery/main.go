// Command gallery runs the component selected by the documentation site.
package main

import (
	"log"
	"os"

	"github.com/xmhrnx/giode/v2"
)

func main() {
	giode.UseGofont()
	newView := dialogView
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "filters":
			newView = filtersView
		case "breakdown":
			newView = breakdownView
		case "themes":
			newView = themesView
		case "autocomplete":
			newView = autocompleteView
		case "datagrid":
			newView = datagridView
		}
	}
	app := giode.New(giode.Config{Title: "Component gallery", Background: "theme.background"})
	if err := app.Run(newView()); err != nil {
		log.Fatal(err)
	}
}
