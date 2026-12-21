package chip

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (c *Chip) WebNode() dom.Node {
	n := dom.Styled("span", c.styles(), c.icon, c.label).With("class", "g-pill")
	if c.onClick != nil {
		n.Tag = "button"
		n = n.With("type", "button").With("onclick", c.onClick).With("aria-pressed", c.selected)
	}
	if c.onRemove != nil {
		return dom.El("span", nil, n, dom.Button("×", c.onRemove).With("aria-label", "Remove "+c.label))
	}
	return n
}
