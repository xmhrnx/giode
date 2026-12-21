package numberinput

import (
	"math"
	"strconv"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (n *NumberInput) WebNode() dom.Node {
	a := n.field.WebNode().Attrs
	delete(a, "onkeydown")
	delete(a, "onblur")
	a["type"] = "number"
	a["value"] = n.value
	a["step"] = n.step
	if n.min > -math.MaxFloat64 {
		a["min"] = n.min
	}
	if n.max < math.MaxFloat64 {
		a["max"] = n.max
	}
	a["oninput"] = dom.Bind(func(s string) {
		if v, err := strconv.ParseFloat(s, 64); err == nil {
			n.Change(v)
		}
	}, n.onChange != nil)
	return dom.El("input", a)
}
