package main

import (
	"fmt"
	"github.com/xmhrnx/giode/v2"
)

func main() {
	app := giode.New(giode.Config{Title: "Viewport"})
	input := giode.Input.Text("Message")
	flip := false
	count := func() int { return 100000 }
	item := func(i int) giode.Element { return giode.Text(fmt.Sprintf("row %d", i)) }
	size := giode.Styles{Width: 360, Height: 180}
	list := giode.VirtualList(count, 30, item, size)
	grid := giode.LazyGrid(count, 100, item, size)
	first := 0
	lazy := giode.LazyList(count, func(i int) any { return first + i }, func(i int) giode.Element { return item(first + i) }, size)
	var r *giode.Router
	r = giode.NewRouter(giode.Route{Path: "/", View: func() giode.Element { return giode.Text("Home") }}, giode.Route{Path: "/team/:id", View: func() giode.Element { return giode.Text("Team " + r.Param("id")) }})
	err := app.Run(func() giode.Element {
		a, b := giode.Box(giode.Styles{}, input).Key("a"), giode.Box(giode.Styles{}, giode.Text("other")).Key("b")
		if flip {
			a, b = b, a
		}
		return giode.Stack(giode.Styles{}, giode.Button("swap").OnClick(func() { flip = !flip; first -= 5 }), a, b, r, r.Link("/team/test", "Open"), list, grid, lazy)
	})
	if err != nil {
		panic(err)
	}
}
