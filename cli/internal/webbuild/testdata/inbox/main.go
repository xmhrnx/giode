// A shared, interactive app with no browser-specific code.
package main

import (
	"context"
	"fmt"

	"github.com/xmhrnx/giode/v2"
)

func main() {
	field := giode.Input.Text("Message")
	status := giode.NewState("pending")
	started, sent := 0, 0
	var app *giode.App
	app = giode.New(giode.Config{Title: "Inbox", OnStartup: func() {
		app.Post(func() { started++ })
	}})
	send := giode.Button("Send").OnClick(func() {
		go func() {
			if err := app.RunOnUI(context.Background(), func() { sent++ }); err != nil {
				panic(err)
			}
			status.Set("delivered")
		}()
	})
	if err := app.Run(func() giode.Element {
		return giode.Stack(giode.Styles{}, field, send, giode.Text("echo "+field.Text()),
			giode.Text(fmt.Sprintf("started %d, sent %d, %s", started, sent, status.Get())))
	}); err != nil {
		panic(err)
	}
}
