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
	content := dom.El("div", dom.Attrs{"style": fmt.Sprintf("transform-origin:top left;transform:scale(%g)", z.scale)}, dom.El("div", dom.Attrs{"style": fmt.Sprintf("transform:rotate(%grad)", z.rotation)}, z.content()))
	return dom.El("div", dom.Attrs{"style": "overflow:auto", "data-g-pinch": true, "onpinch": func(s string) {
		var ratio, delta float32
		if _, err := fmt.Sscan(s, &ratio, &delta); err != nil {
			return
		}
		z.scale = clampf(z.scale*ratio, z.minScale, z.maxScale)
		if z.onRotate != nil {
			z.rotation += delta
			z.onRotate(z.rotation)
		}
		if z.onChange != nil {
			z.onChange(z.scale, z.offset)
		}
	}}, field, content)
}
