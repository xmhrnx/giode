package webview

import (
	"image"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/webdom"
)

func (v *View) WebNode() webdom.Node {
	box := v.BoxElement.WebNode()
	host, ok := apphost.Current()
	if !ok {
		box.Tag = "iframe"
		box.Children = nil
		box = box.With("title", "Embedded page").With("referrerpolicy", "no-referrer")
		if v.source.html {
			return box.With("sandbox", "").With("src", webdom.HTMLDocument(v.source.value))
		}
		return box.With("src", v.source.value)
	}
	return webdom.Managed(box, "webview:"+v.key, func(parent js.Value, prev any) (any, func()) {
		s, _ := prev.(*slot)
		if s == nil {
			s = &slot{host: host, view: v}
			s.driver = openFrame(parent, s.emit, true)
		}
		size := image.Pt(max(1, parent.Get("clientWidth").Int()), max(1, parent.Get("clientHeight").Int()))
		s.update(&placement{view: v, size: size, scale: 1}, image.Rectangle{Max: size})
		return s, s.close
	})
}
