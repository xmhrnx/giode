// Command accessibility opens a contact form for checking keyboard and screen reader behavior.
package main

import (
	"image"
	"log"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/form"
)

func main() {
	giode.UseGofont()
	var open bool
	var saved string
	email := giode.Input.Text("you@example.com")
	contact := form.New()
	contact.Input(
		"email",
		"Email",
		email,
		form.Required("Enter an email address"),
		form.Email(),
	)
	contact.OnSubmit(func(values map[string]string) {
		saved = values["email"]
		contact.MarkClean()
		open = false
	})
	edit := giode.Button("Edit contact").OnClick(func() {
		contact.Reset()
		open = true
	})
	save := giode.Button("Save").OnClick(contact.Submit)
	dialog := giode.Dialog(&open, func() giode.Element {
		return giode.Stack(
			giode.Styles{Width: 320, Gap: 12},
			giode.Text("Contact details"),
			contact.ErrorSummary(),
			contact.Row("email", email),
			save,
		)
	}).Label("Contact details")
	app := giode.New(giode.Config{Title: "Contact settings", Size: image.Pt(640, 480)})
	if err := app.Run(func() giode.Element {
		children := []giode.Element{edit, dialog}
		if saved != "" {
			status := giode.Accessible(giode.Text("Saved "+saved), func(n *giode.SemanticNode) {
				n.Kind, n.Live = giode.SemanticStatus, giode.LivePolite
			})
			children = append(children, status)
		}
		return giode.Stack(giode.Styles{Padding: giode.UniformInset(24)}, children...)
	}); err != nil {
		log.Fatal(err)
	}
}
