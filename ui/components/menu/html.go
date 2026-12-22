package menu

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (b *Bar) WebNode() dom.Node { return dom.El("nav", dom.Attrs{"class": "g-group"}, b.entries) }
func (t *menuTrigger) WebNode() dom.Node {
	return dom.El("details", dom.Attrs{"open": t.menu.open}, dom.El("summary", nil, t.trigger), t.menu.webItems())
}

func (m *Menu) WebNode() dom.Node { return m.webItems().With("hidden", !m.open) }
func (m *Menu) webItems() dom.Node {
	n := dom.Styled("div", m.styles).With("class", "g-menu")
	for _, it := range m.items {
		if it.separator {
			n = n.Add(dom.El("hr", nil))
			continue
		}
		var icon any
		if it.icon != nil {
			icon = it.icon.Icon()
		}
		label := []any{icon, it.label}
		if it.shortcut != "" {
			label = append(label, dom.El("kbd", nil, it.shortcut))
		}
		if it.submenu != nil {
			n = n.Add(dom.El("details", nil, dom.El("summary", nil, label), it.submenu.webItems()))
			continue
		}
		b := dom.Button(label, it.action).With("disabled", it.disabled)
		if it.checked != nil {
			b = b.With("aria-pressed", it.checked())
		}
		n = n.Add(b)
	}
	return n
}
