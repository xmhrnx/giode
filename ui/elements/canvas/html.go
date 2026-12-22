package canvas

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements/internal/base"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

// Canvas reuses the software painter for a static, resolution-independent
// layout box. The pixels travel in the HTML, with no browser drawing runtime.
func Canvas(st styles.Styles, draw func(*Painter)) base.Element {
	return dom.Alternative(nativeCanvas(st, draw), func() dom.Node {
		w, h := int(st.Width), int(st.Height)
		if w <= 0 {
			w = 640
		}
		if h <= 0 {
			h = 320
		}
		size := image.Pt(min(w, 4096), min(h, 4096))
		p := &Painter{gtx: layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size)}, size: size, scale: 1}
		p.out = &p.root
		draw(p)
		dst := image.NewRGBA(image.Rectangle{Max: size})
		p.renderSoft(dst, p.root)
		return dom.Image(dst, "", st)
	})
}
