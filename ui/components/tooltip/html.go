package tooltip

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (t *Tooltip) WebNode() dom.Node { return dom.El("span", dom.Attrs{"title": t.content}, t.trigger) }
