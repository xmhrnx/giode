//go:build !js

package webview

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (v *View) WebNode() dom.Node {
	n := v.BoxElement.WebNode()
	n.Tag = "iframe"
	n.Children = nil
	n = n.With("title", "Embedded page").With("loading", "lazy").With("referrerpolicy", "no-referrer")
	if v.source.html {
		n = n.With("sandbox", "").With("src", dom.HTMLDocument(v.source.value))
	} else if v.source.value != "" {
		n = n.With("src", v.source.value)
	}
	if v.onLoad != nil {
		n = n.With("onload", func() { v.onLoad(v.source.value) })
	}
	return n
}
