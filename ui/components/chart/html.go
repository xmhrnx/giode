package chart

import (
	"fmt"
	"math"
	"strings"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

func Sparkline(values []float64, st ...styles.Styles) elements.Element {
	return dom.Alternative(nativeSparkline(values, st...), func() dom.Node {
		s := styles.Merge(styles.Styles{Width: 120, Height: 32}, st...)
		c := New(Line).SetSeries(Series{Values: values})
		return c.webPlot().With("style", dom.CSS(s, false)).With("role", "img").With("aria-label", fmt.Sprint(values))
	})
}

func (c *Chart) WebNode() dom.Node {
	f := dom.Styled("figure", c.st, dom.El("figcaption", nil, c.title)).With("class", "g-chart")
	if c.desc != "" {
		f = f.Add(dom.El("p", nil, c.desc))
	}
	switch c.kind {
	case Gauge:
		return f.Add(dom.El("meter", dom.Attrs{"min": c.gaugeMin, "max": c.gaugeMax, "value": c.gaugeValue, "aria-label": c.title}), " ", c.gaugeValue)
	case Heatmap:
		table := dom.El("table", dom.Attrs{"class": "g-grid"})
		head := dom.El("tr", nil, dom.El("th", nil))
		for _, s := range c.heatCols {
			head = head.Add(dom.El("th", nil, s))
		}
		table = table.Add(dom.El("thead", nil, head))
		body := dom.El("tbody", nil)
		peak := 0.0
		for _, row := range c.heat {
			for _, v := range row {
				peak = max(peak, math.Abs(v))
			}
		}
		for i, row := range c.heat {
			label := ""
			if i < len(c.heatRows) {
				label = c.heatRows[i]
			}
			tr := dom.El("tr", nil, dom.El("th", nil, label))
			for j, v := range row {
				alpha := 0.0
				if peak > 0 {
					alpha = math.Abs(v) / peak
				}
				cell := dom.El("td", dom.Attrs{"style": fmt.Sprintf("background:rgba(70,135,215,%g)", alpha)}, v)
				if c.onSelect != nil {
					cell.Children = []any{dom.Button(v, func() { c.onSelect(i, j) })}
				}
				tr = tr.Add(cell)
			}
			body = body.Add(tr)
		}
		return f.Add(table.Add(body))
	}
	f = f.Add(c.webPlot())
	data := dom.El("tbody", nil)
	for i, s := range c.series {
		if s.Hidden {
			continue
		}
		for j, pt := range webPoints(s) {
			var value any = pt.Y
			if c.onSelect != nil {
				value = dom.Button(value, func() { c.onSelect(i, j) })
			}
			data = data.Add(dom.El("tr", nil, dom.El("th", nil, s.Name), dom.El("td", nil, c.webLabel(pt, j)), dom.El("td", nil, value)))
		}
	}
	return f.Add(dom.El("details", nil, dom.El("summary", nil, "Chart data"), dom.El("table", nil, data)))
}

func webPoints(s Series) []Point {
	if len(s.Points) > 0 {
		return s.Points
	}
	points := make([]Point, len(s.Values))
	for j, v := range s.Values {
		points[j] = Point{X: float64(j), Y: v}
	}
	return points
}

func (c *Chart) webLabel(p Point, j int) string {
	if p.Label != "" {
		return p.Label
	}
	if j < len(c.categories) {
		return c.categories[j]
	}
	return fmt.Sprint(p.X)
}

func (c *Chart) webPlot() dom.Node {
	n := dom.El("svg", dom.Attrs{"viewBox": "0 0 600 260", "width": "100%", "aria-label": c.title})
	if c.height > 0 {
		n = n.With("height", c.height)
	}
	low, high, minX, maxX := 0.0, 0.0, math.Inf(1), math.Inf(-1)
	for _, s := range c.series {
		if !s.Hidden {
			for _, p := range webPoints(s) {
				if !math.IsNaN(p.Y) && !math.IsInf(p.Y, 0) {
					low = min(low, p.Y)
					high = max(high, p.Y)
					minX = min(minX, p.X)
					maxX = max(maxX, p.X)
				}
			}
		}
	}
	if c.y.Fixed {
		low, high = c.y.Min, c.y.Max
	}
	if high <= low {
		high = low + 1
	}
	if maxX <= minX {
		maxX = minX + 1
	}
	y := func(v float64) float64 { return 245 - 230*(v-low)/(high-low) }
	colors := []string{"#4377dc", "#159679", "#d07634", "#9369db", "#d24e83", "#178ea8"}
	for i, s := range c.series {
		if s.Hidden {
			continue
		}
		col := s.Color
		if col == "" {
			col = colors[i%len(colors)]
		} else {
			col = dom.Color(col)
		}
		points := webPoints(s)
		total := 0.0
		for _, p := range points {
			total += max(0, p.Y)
		}
		angle := -math.Pi / 2
		var line strings.Builder
		var marks []dom.Node
		kind := c.kindOf(&s)
		for j, p := range points {
			if math.IsNaN(p.Y) || math.IsInf(p.Y, 0) {
				continue
			}
			x := 30 + 540*(p.X-minX)/(maxX-minX)
			top := y(p.Y)
			var mark dom.Node
			switch kind {
			case Pie, Donut:
				if total <= 0 || p.Y <= 0 {
					continue
				}
				end := angle + min(1.999999, 2*p.Y/total)*math.Pi
				large := 0
				if end-angle > math.Pi {
					large = 1
				}
				path := fmt.Sprintf("M300 130 L%g %g A120 120 0 %d 1 %g %g Z", 300+120*math.Cos(angle), 130+120*math.Sin(angle), large, 300+120*math.Cos(end), 130+120*math.Sin(end))
				mark = dom.El("path", dom.Attrs{"d": path, "fill": colors[j%len(colors)]})
				angle = end
			case Bar, HorizontalBar, Funnel:
				step := 540 / float64(len(points))
				width := .85 * step / float64(len(c.series))
				mark = dom.El("rect", dom.Attrs{"x": 25 + float64(j)*step + float64(i)*width, "width": width, "y": min(y(0), top), "height": math.Abs(top - y(0)), "fill": col})
				if kind != Bar {
					length := math.Abs(top-y(0)) * 2
					left := 15.0
					if kind == Funnel {
						left = 300 - length/2
					}
					mark = dom.El("rect", dom.Attrs{"x": left, "y": 10 + float64(j)*230/float64(len(points)), "width": length, "height": 200 / float64(len(points)), "fill": col})
				}
			default:
				fmt.Fprintf(&line, "%g,%g ", x, top)
				mark = dom.El("circle", dom.Attrs{"cx": x, "cy": top, "r": max(4, p.Size), "fill": col})
			}
			label := fmt.Sprintf("%s %s: %g", s.Name, c.webLabel(p, j), p.Y)
			if c.onSelect != nil {
				mark = mark.With("onclick", func() { c.onSelect(i, j) }).With("role", "button").With("tabindex", 0).With("aria-label", label)
			}
			marks = append(marks, mark.Add(dom.El("title", nil, label)))
		}
		if line.Len() > 0 && kind != Scatter {
			if kind == Area {
				n = n.Add(dom.El("polygon", dom.Attrs{"points": fmt.Sprintf("30,%g %s570,%g", y(0), line.String(), y(0)), "fill": col, "fill-opacity": 0.22}))
			}
			n = n.Add(dom.El("polyline", dom.Attrs{"points": line.String(), "stroke": col, "stroke-width": 3, "fill": "none"}))
		}
		n = n.Add(marks)
		if kind == Donut {
			n = n.Add(dom.El("circle", dom.Attrs{"cx": 300, "cy": 130, "r": 65, "fill": "Canvas"}))
		}
	}
	return n
}
