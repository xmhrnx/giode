package tabs

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (t *Tabs) WebNode() dom.Node {
	var labels, panels []any
	for _, tab := range t.tabs {
		labels = append(labels, tab.Label)
		panels = append(panels, tab.View())
	}
	return dom.Panels(t.st, labels, panels, t.selected, t.onChange != nil, func(i int) {
		if i != t.selected {
			t.SetSelected(i)
			if t.onChange != nil {
				t.onChange(i)
			}
		}
	})
}
