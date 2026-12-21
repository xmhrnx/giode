package webdom

import (
	"fmt"
	"strings"
)

// Viewport holds the last browser measurements for a retained control.
type Viewport struct {
	Top, Width, Height, Max int
	Sizes                   map[int]int
}

// Observe reports the viewport and, for variable rows, only mounted heights.
func (v *Viewport) Observe(n Node, changed func()) Node {
	return n.With("data-g-window", "").With("data-g-top", v.Top).With("onscroll", func(raw string) {
		r := strings.NewReader(raw)
		var y, w, h, m int
		if _, err := fmt.Fscan(r, &y, &w, &h, &m); err != nil || h <= 0 || w <= 0 {
			return
		}
		if w != v.Width {
			v.Sizes = nil
		}
		v.Top, v.Width, v.Height, v.Max = y, w, h, m
		for {
			var i, size int
			if _, err := fmt.Fscan(r, &i, &size); err != nil {
				break
			}
			if size <= 0 || i < 0 {
				continue
			}
			if v.Sizes == nil {
				v.Sizes = make(map[int]int)
			}
			v.Sizes[i] = size
		}
		if changed != nil {
			changed()
		}
	})
}
func (v *Viewport) HeightOrDefault() int {
	if v.Height == 0 {
		return 600
	}
	return v.Height
}

func Spacer(height int, table bool) any {
	if height <= 0 {
		return nil
	}
	a := Attrs{"aria-hidden": true, "style": fmt.Sprintf("height:%dpx;flex:none;grid-column:1/-1", height)}
	if table {
		return El("tr", a, El("td", Attrs{"style": "padding:0;border:0", "colspan": 1000}))
	}
	return El("div", a)
}

const ViewportCSS = ";display:block;overflow:auto;min-height:0;max-height:100dvh;overflow-anchor:none"
