package progress

import "github.com/xmhrnx/giode/v2/internal/webdom"

func (p *ProgressElement) WebNode() webdom.Node {
	return webdom.Node{Tag: "progress", Attrs: map[string]any{"max": 1, "value": p.value, "style": webdom.CSS(p.st, false)}}
}
