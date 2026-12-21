package skiplink

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (w landmarkElement) WebNode() dom.Node {
	return dom.El("div", dom.Attrs{"id": w.l.name, "tabindex": -1}, w.el)
}

func (s *SkipLink) WebNode() dom.Node {
	return dom.Styled("a", s.st, s.label).With("href", "#"+s.target.name).With("class", "g-skip")
}

func (r ringed) WebNode() dom.Node { return dom.El("span", nil, r.el) }
