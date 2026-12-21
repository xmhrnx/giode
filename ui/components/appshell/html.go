package appshell

import (
	"fmt"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

func New(cfg Config, st ...styles.Styles) elements.Element {
	return dom.Alternative(nativeShell(cfg, st...), func() dom.Node {
		n := dom.Styled("div", first(st)).With("class", "g-shell")
		slot := func(tag string, s *Slot) {
			if s == nil {
				return
			}
			dim := "height"
			if tag == "nav" || tag == "aside" {
				dim = "width"
			}
			n = n.Add(dom.El(tag, dom.Attrs{"style": dom.CSS(s.st, false) + fmt.Sprintf(";%s:%dpx", dim, s.size)}, s.content))
		}
		slot("header", cfg.Header)
		slot("nav", cfg.Navbar)
		n = n.Add(dom.El("main", nil, cfg.Main))
		slot("aside", cfg.Aside)
		slot("footer", cfg.Footer)
		return n
	})
}
