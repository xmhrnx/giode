package main

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
)

type records struct{}

func (records) Len() int                  { return 100000 }
func (records) Value(i int, _ string) any { return fmt.Sprintf("record %d", i) }

func main() {
	app := giode.New(giode.Config{Title: "Viewport"})
	var committed, sent string
	input := giode.Input.Text("Message").OnChange(func(value string) { committed = value })
	composer := giode.Input.Text("Composer").Multiline(true).SubmitOn(giode.SubmitEnterUnlessShift).Submit(func(value string) { sent = value })
	flip := false
	count := func() int { return 100000 }
	item := func(i int) giode.Element { return giode.Text(fmt.Sprintf("row %d", i)) }
	size := giode.Styles{Width: 360, Height: 180}
	list := giode.VirtualList(count, 30, item, size)
	grid := giode.LazyGrid(count, 100, item, size)
	first := 0
	lazy := giode.LazyList(count, func(i int) any { return first + i }, func(i int) giode.Element { return item(first + i) }, size)
	table := giode.DataGrid(records{}, []giode.DataGridColumn{{Key: "name", Title: "Name"}}, size)
	var r *giode.Router
	r = giode.NewRouter(giode.Route{Path: "/", View: func() giode.Element { return giode.Text("Home") }}, giode.Route{Path: "/team/:id", View: func() giode.Element { return giode.Text("Team " + r.Param("id")) }})
	err := app.Run(func() giode.Element {
		a, b := giode.Box(giode.Styles{}, input).Key("a"), giode.Box(giode.Styles{}, giode.Text("other")).Key("b")
		if flip {
			a, b = b, a
		}
		start, end := input.Selection()
		status := giode.Text(fmt.Sprintf("selection %d-%d, committed %s, sent %s", start, end, committed, sent))
		return giode.Stack(giode.Styles{}, giode.Button("swap").OnClick(func() { flip = !flip; first -= 5 }), a, b, status, composer, r, r.Link("/team/test", "Open"), list, grid, lazy, table)
	})
	if err != nil {
		panic(err)
	}
}
