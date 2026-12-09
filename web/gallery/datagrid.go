package main

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/datagrid"
)

func datagridView() func() giode.Element {
	stops := []map[string]string{
		{"city": "Kyoto", "station": "Kyoto Station"},
		{"city": "Berlin", "station": "Hauptbahnhof"},
		{"city": "Paris", "station": "Gare du Nord"},
		{"city": "Barcelona", "station": "Sants"},
	}
	source := datagrid.NewSliceSource(stops, func(stop map[string]string, key string) any {
		return stop[key]
	})
	grid := giode.DataGrid(source, []giode.DataGridColumn{
		{Key: "city", Title: "City", Sortable: true},
		{Key: "station", Title: "Station", Sortable: true},
	}).Checkboxes(true)
	return func() giode.Element {
		return giode.Stack(giode.Styles{Width: -1, Height: -1}, grid)
	}
}
