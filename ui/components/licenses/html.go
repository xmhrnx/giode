package licenses

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (v *View) WebNode() dom.Node {
	n := dom.Styled("section", v.st)
	for _, l := range v.licenses {
		n = n.Add(dom.El("details", dom.Attrs{"open": v.open[l.Module]}, dom.El("summary", nil, l.Module, " ", l.Version, " ", l.Type), dom.El("pre", nil, l.Text)))
	}
	return n
}
