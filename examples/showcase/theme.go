package main

import "github.com/xmhrnx/giode/v2"

// The same controls and native frame follow both palette and mode changes.
type themePage struct {
	themes []giode.Theme
	index  int
	next   giode.Element
	toggle giode.Element
}

func NewThemePage() *themePage {
	p := &themePage{themes: giode.Themes()}
	p.next = giode.Button("Next theme").OnClick(func() {
		p.index = (p.index + 1) % len(p.themes)
		giode.SetTheme(p.themes[p.index])
	})
	p.toggle = giode.Button("Light / dark").Variant(giode.VariantOutlined).OnClick(giode.ToggleMode)
	return p
}

func (p *themePage) View() giode.Element {
	return giode.Stack(
		giode.Styles{
			Align:        giode.AlignCenter,
			Padding:      giode.UniformInset(12),
			Background:   "theme.surface",
			BorderWidth:  1,
			BorderColor:  "theme.border",
			BorderRadius: 8,
			Gap:          10,
			Width:        180,
		},
		giode.Text("Theme", giode.Styles{FontSize: 20}),
		giode.Text(string(p.themes[p.index])+" · "+string(giode.CurrentMode()), giode.Styles{Color: "theme.muted"}),
		p.next,
		p.toggle,
	)
}
