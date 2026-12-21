package progress

import (
	"fmt"
	"github.com/xmhrnx/giode/v2/internal/webdom"
)

func (p *ProgressElement) WebNode() webdom.Node {
	st := p.st
	gradient := webdom.Gradient(st.BackgroundGradient)
	st.BackgroundGradient = nil
	css := webdom.CSS(st, false)
	if st.Color != "" {
		css += "accent-color:" + webdom.Color(st.Color) + ";"
	}
	if gradient != "" {
		css += "--g-progress:" + gradient + ";"
	}
	label := p.label
	if label == "" {
		label = fmt.Sprintf("%g%%", 100*p.value)
	}
	return webdom.El("progress", webdom.Attrs{"max": 1, "value": p.value, "style": css, "aria-label": label, "class": "g-progress"})
}
