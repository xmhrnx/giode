package autocomplete

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (a *AutoComplete) WebNode() dom.Node {
	field := a.field.WebNode()
	if a.onSelect != nil {
		field = field.With("onchange", func(v string) {
			for _, s := range a.options {
				if s == v {
					a.SetText(v)
					a.onSelect(v)
					break
				}
			}
		})
	}
	return dom.Suggestions(field, a.options)
}
