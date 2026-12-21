// Package playground hosts isolated component previews in a development app.
package playground

import (
	"fmt"

	"github.com/xmhrnx/giode/v2/ui"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

type Story struct {
	Name     string
	View     func() ui.Element
	Controls func() ui.Element
}
type Gallery struct {
	stories               []Story
	current, width, theme int
	buttons               []ui.Element
}

func New(stories ...Story) *Gallery {
	g := &Gallery{stories: stories, width: 375}
	for i, s := range stories {
		g.buttons = append(g.buttons, ui.Button(s.Name).OnClick(func() { g.current = i }))
	}
	for _, width := range []int{320, 375, 768, 1280} {
		g.buttons = append(g.buttons, ui.Button(fmt.Sprint(width)).OnClick(func() { g.width = width }))
	}
	g.buttons = append(g.buttons, ui.Button("Light / dark").OnClick(ui.ToggleMode), ui.Button("Next theme").OnClick(func() {
		themes := ui.Themes()
		g.theme = (g.theme + 1) % len(themes)
		ui.SetTheme(themes[g.theme])
	}))
	return g
}

// View uses the app theme. Run it in a separate development app.
func (g *Gallery) View() ui.Element {
	if len(g.stories) == 0 {
		return ui.Text("No stories")
	}
	s := g.stories[g.current]
	children := []ui.Element{ui.Row(ui.Styles{Gap: 6, Wrap: "wrap"}, g.buttons...)}
	if s.Controls != nil {
		children = append(children, s.Controls())
	}
	children = append(children, ui.Box(ui.Styles{Width: properties.Width(g.width)}, s.View()))
	return ui.Stack(ui.Styles{Gap: 12}, children...)
}
