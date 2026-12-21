package emojipicker

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (p *Picker) WebNode() dom.Node {
	n := dom.El("div", dom.Attrs{"data-g-filter": true, "class": "g-emoji"}, dom.El("input", dom.Attrs{"type": "search", "aria-label": "Search emoji"}))
	for i, d := range emojis {
		label := d.public().Name
		n = n.Add(dom.Button(d.withTone(p.tone), nil).With("title", label).With("aria-label", label).With("data-option", label).With("onclick", dom.Bind(func() { p.pick(i) }, p.onPick != nil)))
	}
	return n
}
