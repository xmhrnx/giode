package native

import (
	"image"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/internal/webdom"
)

func (c *Control[T]) WebNode() webdom.Node {
	box := c.BoxElement.WebNode()
	box.Children = nil
	n := c.n
	if n.hidden {
		return box.With("hidden", true)
	}
	host, ok := apphost.Current()
	if !ok || n.target != "" && n.target != "js" && n.target != "web" || n.props.Kind == "map" || n.props.Kind == "custom" {
		if n.fallback != nil {
			return box.Add(n.fallback)
		}
		s := &slot{host: host, n: n}
		return box.Add(s.replacement(n.props))
	}
	return webdom.Managed(box, "native:"+n.props.Kind+":"+n.key, func(parent js.Value, prev any) (any, func()) {
		s, _ := prev.(*slot)
		if s == nil {
			s = &slot{host: host, n: n}
			s.mount(&renderer{open: func(_ platform.Host, kind string, id uint64) (driver, error) { return openDOM(parent, kind, id, true) }})
		}
		size := image.Pt(max(1, parent.Get("clientWidth").Int()), max(1, parent.Get("clientHeight").Int()))
		s.update(&pending{n: n, size: size, scale: 1}, image.Rectangle{Max: size})
		return s, s.close
	})
}
