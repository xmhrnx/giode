package base

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (m *memoEl) WebNode() dom.Node {
	return dom.El("div", dom.Attrs{"style": "display:contents"}, m.build())
}

func (a accessible) WebNode() dom.Node {
	n := SemanticNode{Kind: SemanticText}
	if a.fn != nil {
		a.fn(&n)
	}
	return semanticWeb(n, a.el)
}

func (a accessibleGroup) WebNode() dom.Node { return semanticWeb(a.n, a.el) }
func semanticWeb(s SemanticNode, el Element) dom.Node {
	n := dom.El("div", dom.Attrs{"style": "display:contents"}, el)
	if s.Kind == SemanticHeading {
		n = dom.El(fmt.Sprintf("h%d", max(1, min(6, s.Level))), nil, el)
	}
	switch s.Kind {
	case SemanticAlert, SemanticStatus, SemanticGroup, SemanticList, SemanticListItem, SemanticToolbar:
		n = dom.El("div", dom.Attrs{"role": string(s.Kind)}, el)
	case SemanticProgress:
		n = dom.El("div", dom.Attrs{"role": "progressbar", "aria-valuetext": s.Value}, el)
	case SemanticImage:
		n = dom.El("div", dom.Attrs{"role": "img"}, el)
	}
	if s.Label != "" {
		n = n.With("aria-label", s.Label)
	}
	return n
}
