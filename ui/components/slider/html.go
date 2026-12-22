package slider

import (
	"strconv"

	"github.com/xmhrnx/giode/v2/internal/webdom"
)

func (s *Slider) WebNode() webdom.Node {
	change := func(value string) {
		v, err := strconv.ParseFloat(value, 32)
		if err != nil {
			return
		}
		s.SetValue(float32(v))
		if s.onChange != nil {
			s.onChange(s.value)
		}
	}
	return webdom.Node{Tag: "input", Attrs: map[string]any{"type": "range", "min": 0, "max": 1, "step": "any", "value": s.value, "style": webdom.CSS(s.st, false), "oninput": webdom.Bind(change, s.onChange != nil)}}
}
