package iconbutton

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (b *Button) WebNode() dom.Node {
	n := dom.Button(b.icon, nil).With("style", dom.CSS(b.st, false)).With("aria-label", b.label)
	if b.onClick != nil {
		n = n.With("onclick", func() { b.activations++; b.onClick() })
	}
	return n
}
