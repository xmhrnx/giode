package main

import (
	"log"

	"github.com/xmhrnx/giode/v2"
)

func main() {
	giode.UseGofont()
	app := giode.New(giode.Config{Title: "GOX Counter", Resizable: true})
	count := 0
	increment := giode.Button("Add").OnClick(func() { count++ })
	if err := app.Run(func() giode.Element {
		return counter(count, increment)
	}); err != nil {
		log.Fatal(err)
	}
}
