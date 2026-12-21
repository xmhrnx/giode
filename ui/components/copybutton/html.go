package copybutton

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (c *CopyButton) WebNode() dom.Node {
	text := ""
	if c.text != nil {
		text = c.text()
	}
	n := dom.Button(c.label, nil).With("style", dom.CSS(c.st, false)).With("data-g-copy", text).With("data-g-copied", c.copied)
	if c.onCopy != nil {
		n = n.With("onclick", func() { c.onCopy(text) })
	}
	return n
}
