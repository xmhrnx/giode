package box

import "github.com/xmhrnx/giode/v2/internal/webdom"

// WebNode describes the element for HTML rendering.
func (b *BoxElement) WebNode() webdom.Node {
	attrs := map[string]any{"style": webdom.CSS(b.st, true)}
	if b.key != "" {
		attrs["data-g-key"] = b.key
	}
	tag := "div"
	if b.press != nil {
		tag = "button"
		attrs["type"] = "button"
		attrs["onclick"] = b.press.Click
	}
	return webdom.Node{Tag: tag, Attrs: attrs, Children: []any{b.children}}
}

func (p *Pressable) WebNode() webdom.Node {
	n := webdom.El("div", webdom.Attrs{"style": webdom.CSS(p.st, true)})
	if p.content != nil {
		n = n.Add(p.content(PressState{Disabled: p.disabled}))
	}
	if p.onClick != nil || p.onPrimary != nil || p.onPress != nil {
		n.Tag = "button"
		n = n.With("type", "button").With("disabled", p.disabled).With("onclick", p.Click)
	}
	if p.label != "" {
		n = n.With("aria-label", p.label)
	}
	if p.onDouble != nil {
		n = n.With("ondblclick", func() { p.onDouble(ClickEvent{Clicks: 2}) })
	}
	if p.onSecondary != nil {
		n = n.With("oncontextmenu", func() { p.onSecondary(ClickEvent{Clicks: 1}) })
	}
	return n
}
