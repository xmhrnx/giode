package platform

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (empty) WebNode() dom.Node { return dom.El("span", dom.Attrs{"hidden": true}) }
