package main

import "github.com/xmhrnx/giode/v2"

func breakdownView() func() giode.Element {
	mode := giode.SegmentedControl("Grid", "Rings", "Tiles")
	values := []float64{50, 30, 20}
	nodes := []giode.ChartNode{{Label: "Rent", Value: 50}, {Label: "Travel", Value: 30}, {Label: "Food", Value: 20}}
	charts := []giode.Element{giode.WaffleChart(values), giode.SunburstChart(nodes), giode.Treemap(nodes)}
	return func() giode.Element {
		return giode.Stack(giode.Styles{Padding: giode.UniformInset(16), Width: -1, Gap: 12},
			giode.Group(giode.Styles{}, mode,
				giode.ColorSwatch("theme.chart1"), giode.Text("Rent 50%"),
				giode.ColorSwatch("theme.chart2"), giode.Text("Travel 30%"),
				giode.ColorSwatch("theme.chart3"), giode.Text("Food 20%")),
			charts[mode.Selected()])
	}
}
