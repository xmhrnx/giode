package zoom

import (
	"fmt"
	"strconv"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (z *Zoom) WebNode() dom.Node {
	field := dom.El("input", dom.Attrs{"type": "range", "aria-label": "Zoom", "min": z.minScale, "max": z.maxScale, "value": z.scale, "step": "any", "data-g-zoom": true})
	field = field.With("oninput", dom.Bind(func(value string) {
		if v, err := strconv.ParseFloat(value, 32); err == nil {
			z.scale = float32(v)
			if z.onChange != nil {
				z.onChange(z.scale, z.offset)
			}
		}
	}, z.onChange != nil))
	return dom.El("div", dom.Attrs{"style": "overflow:auto"}, field, dom.El("div", dom.Attrs{"style": "transform-origin:top left;transform:scale(" + fmt.Sprint(z.scale) + ")"}, z.content()))
}
