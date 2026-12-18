package main

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
)

func filtersView() func() giode.Element {
	price := giode.RangeSlider(.2, .8)
	rating := giode.Rating(5)
	rating.SetValue(3)
	reset := giode.Button("Reset").Variant(giode.VariantGhost).OnClick(func() {
		price.SetRange(0, 1)
		rating.SetValue(0)
	})
	return func() giode.Element {
		low, high := price.Range()
		label := fmt.Sprintf("$%.0f – $%.0f", low*500, high*500)
		return giode.Stack(giode.Styles{Padding: giode.UniformInset(16), Width: -1},
			giode.Card(giode.Styles{Width: -1},
				giode.Group(giode.Styles{Width: -1, Justify: giode.JustifySpaceBetween}, giode.Text("Nightly rate"), reset),
				giode.Text(label, giode.Styles{FontSize: 22, FontWeight: "bold"}), price,
				giode.Group(giode.Styles{}, giode.Text("Minimum stars"), rating)))
	}
}
