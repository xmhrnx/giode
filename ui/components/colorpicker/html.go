package colorpicker

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (c *ColorPicker) WebNode() dom.Node {
	val := c.Value()
	if len(val) > 7 {
		val = val[:7]
	}
	change := func(v string) {
		c.SetValue(v)
		if c.onChange != nil {
			c.onChange(c.Value())
		}
	}
	field := dom.Styled("input", c.st).With("type", "color").With("value", val).With("aria-label", "Color").With("oninput", dom.Bind(change, c.onChange != nil))
	var colors []string
	for _, p := range c.presets {
		colors = append(colors, p.value)
	}
	if c.alpha {
		field = field.With("alpha", true)
	}
	return dom.Suggestions(field, colors)
}
