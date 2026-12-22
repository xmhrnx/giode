package doctabs

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (d *DocTabs) WebNode() dom.Node {
	n := dom.Styled("div", d.st).With("class", "g-group")
	for _, tab := range d.tabs {
		text := tab.Title
		if tab.Modified {
			text += " •"
		}
		n = n.Add(dom.Button([]any{tab.Icon, text}, nil).With("title", tab.Tooltip).With("aria-pressed", d.selected == tab.ID).With("data-g-select", true).With("onclick", dom.Bind(func() { d.selectTab(tab.ID) }, d.onSelect != nil)))
		if d.closable && !tab.Pinned && (d.onClose != nil || d.onCloseTabs != nil) {
			n = n.Add(dom.Button("×", func() { d.requestClose([]string{tab.ID}) }).With("aria-label", "Close "+tab.Title))
		}
	}
	if d.onNew != nil {
		n = n.Add(dom.Button("+", d.onNew).With("aria-label", "New tab"))
	}
	return n
}
