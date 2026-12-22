package segmented

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (c *Control) WebNode() dom.Node {
	var labels []any
	for i, s := range c.options {
		var icon any
		if i < len(c.icons) {
			icon = c.icons[i]
		}
		labels = append(labels, []any{icon, s})
	}
	return dom.Choices(c.st, labels, c.selected, c.onChange != nil, func(i int) {
		if i != c.selected {
			c.SetSelected(i)
			if c.onChange != nil {
				c.onChange(i)
			}
		}
	})
}
