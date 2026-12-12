package main

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
)

func themesView() func() giode.Element {
	themes := giode.Themes()
	index := 0
	next := giode.Button("Next theme").OnClick(func() {
		index = (index + 1) % len(themes)
		giode.SetTheme(themes[index])
	})
	mode := giode.Button("Light / dark").Variant(giode.VariantOutlined).OnClick(giode.ToggleMode)
	review := giode.Input.Checkbox("Review the design")
	share := giode.Input.Checkbox("Share with the team")
	review.SetChecked(true)

	return func() giode.Element {
		var fraction float32
		for _, task := range []*giode.CheckboxElement{review, share} {
			if task.Checked() {
				fraction += 0.5
			}
		}
		label := fmt.Sprintf("%s · %s", themes[index], giode.CurrentMode())
		return giode.Stack(giode.Styles{Padding: giode.UniformInset(20), Gap: 16, Width: -1},
			giode.Row(giode.Styles{Gap: 10}, next, mode, giode.Text(label, giode.Styles{Color: "theme.muted"})),
			giode.Stack(giode.Styles{
				Background: "theme.surface", Padding: giode.UniformInset(16),
				BorderRadius: 12, Width: -1, Gap: 12,
			},
				giode.Text("Project checklist", giode.Styles{FontWeight: giode.FontWeightSemiBold}),
				giode.Progress(fraction),
				review, share,
			),
		)
	}
}
