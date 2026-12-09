package main

import "github.com/xmhrnx/giode/v2"

func dialogView() func() giode.Element {
	var open bool
	show := giode.Button("Open dialog").OnClick(func() { open = true })
	closeButton := giode.Button("Close").OnClick(func() { open = false })
	dialog := giode.Dialog(&open, func() giode.Element {
		return giode.Stack(giode.Styles{Gap: 12},
			giode.Text("Your changes are saved."),
			closeButton,
		)
	}, giode.Styles{Background: "theme.surface"}).Label("Changes saved")
	return func() giode.Element {
		return giode.Stack(giode.Styles{Padding: giode.UniformInset(20)}, show, dialog)
	}
}
