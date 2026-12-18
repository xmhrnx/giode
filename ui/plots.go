package ui

import (
	"fmt"
	"math"

	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// AreaChart plots filled series.
func AreaChart(series []ChartSeries) *ChartElement { return Chart(ChartArea).SetSeries(series...) }

// BarChart compares categories using vertical bars.
func BarChart(series []ChartSeries) *ChartElement { return Chart(ChartBar).SetSeries(series...) }

// LineChart connects values in series order.
func LineChart(series []ChartSeries) *ChartElement { return Chart(ChartLine).SetSeries(series...) }

// ScatterChart plots numeric pairs from ChartSeries.Points.
func ScatterChart(series []ChartSeries) *ChartElement {
	return Chart(ChartScatter).SetSeries(series...)
}

// BubbleChart reads the relative radius from ChartPoint.Size.
func BubbleChart(series []ChartSeries) *ChartElement { return ScatterChart(series) }

// CompositeChart combines series with different Kind values.
func CompositeChart(series []ChartSeries) *ChartElement { return Chart(ChartBar).SetSeries(series...) }

// PieChart shows shares as wedges.
func PieChart(labels []string, values []float64) *ChartElement {
	return Chart(ChartPie).Categories(labels...).SetSeries(ChartSeries{Values: values})
}

// DonutChart shows shares around a central total.
func DonutChart(labels []string, values []float64) *ChartElement {
	return Chart(ChartDonut).Categories(labels...).SetSeries(ChartSeries{Values: values})
}

// FunnelChart compare successive stages.
func FunnelChart(labels []string, values []float64) *ChartElement {
	return Chart(ChartFunnel).Categories(labels...).SetSeries(ChartSeries{Values: values})
}

// BarsList draws horizontal bars with category labels.
func BarsList(labels []string, values []float64) *ChartElement {
	return Chart(ChartHorizontalBar).Categories(labels...).SetSeries(ChartSeries{Values: values})
}

// Heatmap colors a matrix of row and column values.
func Heatmap(rows, columns []string, values [][]float64) *ChartElement {
	return Chart(ChartHeatmap).SetHeatmap(rows, columns, values)
}

// MatrixChart shows a numeric matrix on the heatmap scale.
func MatrixChart(rows, columns []string, values [][]float64) *ChartElement {
	return Heatmap(rows, columns, values)
}

// GaugeChart shows a value on a bounded arc.
func GaugeChart(value, low, high float64) *ChartElement {
	return Chart(ChartGauge).SetGauge(value, low, high)
}

func seriesColor(i int) string { return fmt.Sprintf("theme.chart%d", i%6+1) }
func plot(label string, height int, st []Styles, draw func(*Painter)) Element {
	s := styles.Merge(Styles{Width: -1, Color: "theme.primary"}, st...)
	if s.Height == 0 {
		s.Height = properties.Height(height)
	}
	return AccessibleGroup(SemanticNode{Kind: SemanticImage, Label: label}, Canvas(s, func(p *Painter) {
		if p.Width() > 2 && p.Height() > 2 {
			draw(p)
		}
	}))
}
func positive(x float64) float64 {
	if x > 0 && !math.IsInf(x, 0) {
		return x
	}
	return 0
}
func maximum(values []float64) float64 {
	var m float64
	for _, v := range values {
		m = max(m, positive(v))
	}
	if m == 0 {
		return 1
	}
	return m
}

// BulletChart compares a value with a target and three qualitative bands.
func BulletChart(value, target, limit float64, st ...Styles) Element {
	return plot(fmt.Sprintf("%g of %g, target %g", value, limit, target), 48, st, func(p *Painter) {
		w, h := p.Width(), p.Height()
		scale := maximum([]float64{limit, value, target})
		for i, v := range []float32{1, .8, .5} {
			p.Rect(0, 0, v*w, h, 2, Mix("theme.text", "theme.background", .08+.06*float64(i)))
		}
		p.Rect(0, h*.28, w*float32(positive(value)/scale), h*.44, 1, "theme.primary")
		x := w * float32(positive(target)/scale)
		p.Line(x, h*.1, x, h*.9, 3, "theme.text")
	})
}

// Candle contains one financial period's opening, high, low and closing prices.
type Candle struct{ Open, High, Low, Close float64 }

// CandlestickChart draws increasing and decreasing price bars with wicks.
func CandlestickChart(candles []Candle, st ...Styles) Element {
	return plot("Price history", 240, st, func(p *Painter) {
		if len(candles) == 0 {
			return
		}
		high, low := candles[0].High, candles[0].Low
		for _, c := range candles {
			high = max(high, c.High, c.Open, c.Close)
			low = min(low, c.Low, c.Open, c.Close)
		}
		y := func(v float64) float32 {
			if high == low {
				return p.Height() / 2
			}
			return 2 + (p.Height()-4)*float32((high-v)/(high-low))
		}
		w := p.Width() / float32(len(candles))
		for i, c := range candles {
			x := (float32(i) + .5) * w
			color := "theme.success"
			if c.Close < c.Open {
				color = "theme.danger"
			}
			p.Line(x, y(c.High), x, y(c.Low), 1, color)
			top, bottom := y(max(c.Close, c.Open)), y(min(c.Close, c.Open))
			p.Rect(x-.32*w, top, w*.64, max(1, bottom-top), 1, color)
		}
	})
}

// WaffleChart allocates a hundred cells in proportion to positive values.
func WaffleChart(values []float64, st ...Styles) Element {
	return plot("Share of total", 200, st, func(p *Painter) {
		var total float64
		for _, v := range values {
			total += positive(v)
		}
		if total == 0 {
			return
		}
		size := min(p.Width(), p.Height()) / 10
		start := 0
		sum := 0.
		for i, v := range values {
			sum += positive(v)
			end := int(math.Round(100 * sum / total))
			for j := start; j < end; j++ {
				p.Rect((p.Width()-size*10)/2+float32(j%10)*size, float32(9-j/10)*size, size*.9, size*.9, 2, seriesColor(i))
			}
			start = end
		}
	})
}

// RadialBarChart shows concentric values relative to their maximum.
func RadialBarChart(values []float64, st ...Styles) Element {
	return plot("Radial bars", 220, st, func(p *Painter) {
		scale := maximum(values)
		x, y := p.Width()/2, p.Height()/2
		step := min(x, y) / float32(len(values)+1)
		for i, v := range values {
			r := step * float32(len(values)-i)
			p.Arc(x, y, r, step*.7, 0, 360, "theme.border")
			if v > 0 {
				p.Arc(x, y, r, step*.7, 0, float32(positive(v)/scale)*360, seriesColor(i))
			}
		}
	})
}

// RadarChart compares series on equally spaced category axes.
func RadarChart(labels []string, series []ChartSeries, st ...Styles) Element {
	return plot("Radar", 270, st, func(p *Painter) {
		if len(labels) < 3 {
			return
		}
		x, y := p.Width()/2, p.Height()/2
		r := min(x, y) * .76
		point := func(i int, v float64) (float32, float32) {
			angle := 2 * math.Pi * float64(i) / float64(len(labels))
			return x + r*float32(v*math.Sin(angle)), y - r*float32(v*math.Cos(angle))
		}
		var scale float64
		for _, s := range series {
			scale = max(scale, maximum(s.Values))
		}
		for i, label := range labels {
			a, b := point(i, 1)
			p.Line(x, y, a, b, 1, "theme.border")
			a, b = point(i, 1.14)
			p.Text(a, b, label, TextAnchorCenter, Styles{FontSize: 11})
		}
		for i := 1; i <= 4; i++ {
			p.Arc(x, y, float32(i)*r/4, 1, 0, 360, "theme.border")
		}
		for k, s := range series {
			if s.Hidden {
				continue
			}
			c := s.Color
			if c == "" {
				c = seriesColor(k)
			}
			path := p.Path()
			for i := range labels {
				var v float64
				if i < len(s.Values) {
					v = positive(s.Values[i]) / scale
				}
				a, b := point(i, v)
				if i == 0 {
					path.MoveTo(a, b)
				} else {
					path.LineTo(a, b)
				}
				p.Circle(a, b, 3, c)
			}
			path.Close()
			path.Fill(Alpha(c, .16))
			path.Stroke(2, c)
		}
	})
}

// ChartNode is a hierarchy for area and radial partitions.
// A branch gets its weight from the sum of its leaves.
type ChartNode struct {
	Label, Color string
	Value        float64
	Children     []ChartNode
}
type partition struct {
	name, color string
	weight      float64
	children    []partition
}

func partitions(nodes []ChartNode, depth int) (out []partition, total float64, levels int) {
	if depth >= 32 {
		return
	}
	for i, n := range nodes {
		children, w, d := partitions(n.Children, depth+1)
		if len(n.Children) == 0 {
			w = positive(n.Value)
		}
		if w <= 0 {
			continue
		}
		c := n.Color
		if c == "" {
			c = seriesColor(i + depth)
		}
		total += w
		levels = max(levels, 1+d)
		out = append(out, partition{n.Label, c, w, children})
	}
	return
}

// Treemap subdivides each rectangle along its longest side.
func Treemap(nodes []ChartNode, st ...Styles) Element {
	parts, total, _ := partitions(nodes, 0)
	return plot("Treemap", 260, st, func(p *Painter) {
		var draw func([]partition, float64, float32, float32, float32, float32)
		draw = func(parts []partition, sum float64, x, y, w, h float32) {
			across := w >= h
			for _, node := range parts {
				a, b := w, h
				if across {
					a *= float32(node.weight / sum)
				} else {
					b *= float32(node.weight / sum)
				}
				if a > 2 && b > 2 {
					p.Rect(x+1, y+1, a-2, b-2, 2, node.color)
					if len(node.children) > 0 {
						draw(node.children, node.weight, x+2, y+2, a-4, b-4)
					} else if a > 44 && b > 20 {
						p.Text(x+a/2, y+b/2, node.name, TextAnchorCenter, Styles{Color: kit.OnFill(node.color), FontSize: 12})
					}
				}
				if across {
					x += a
				} else {
					y += b
				}
			}
		}
		draw(parts, total, 0, 0, p.Width(), p.Height())
	})
}

// SunburstChart draws each hierarchy level as a ring.
func SunburstChart(nodes []ChartNode, st ...Styles) Element {
	parts, total, levels := partitions(nodes, 0)
	return plot("Sunburst", 260, st, func(p *Painter) {
		x, y := p.Width()/2, p.Height()/2
		step := min(x, y) / float32(levels+1)
		var draw func([]partition, float64, float32, float32, float32)
		draw = func(parts []partition, sum float64, r, start, sweep float32) {
			for _, node := range parts {
				angle := sweep * float32(node.weight/sum)
				p.Sector(x, y, r, r+step*.97, start, angle*.995, node.color)
				draw(node.children, node.weight, r+step, start, angle)
				start += angle
			}
		}
		draw(parts, total, step, 0, 360)
	})
}

// Flow connects a source category to a destination.
type Flow struct {
	From, To string
	Value    float64
	Color    string
}

// SankeyChart groups flows at both ends and scales each ribbon by value.
func SankeyChart(flows []Flow, st ...Styles) Element {
	return plot("Flows", 260, st, func(p *Painter) {
		type lane struct {
			name        string
			sum, offset float64
		}
		left, right := map[string]*lane{}, map[string]*lane{}
		var src, dst []*lane
		var total float64
		for _, f := range flows {
			v := positive(f.Value)
			if v == 0 {
				continue
			}
			if left[f.From] == nil {
				left[f.From] = &lane{name: f.From}
				src = append(src, left[f.From])
			}
			if right[f.To] == nil {
				right[f.To] = &lane{name: f.To}
				dst = append(dst, right[f.To])
			}
			left[f.From].sum += v
			right[f.To].sum += v
			total += v
		}
		if total == 0 {
			return
		}
		w, h := p.Width(), p.Height()
		gap := min(10., float64(h)/float64(max(len(src), len(dst)))*.25)
		scale := (float64(h) - gap*float64(max(len(src), len(dst))-1)) / total
		for side, items := range [][]*lane{src, dst} {
			var y float64
			for i, l := range items {
				l.offset = y
				height := l.sum * scale
				x, label, anchor := float32(0), float32(9), TextAnchorLeft
				if side == 1 {
					x, label, anchor = w-6, w-9, TextAnchorRight
				}
				p.Rect(x, float32(y), 6, float32(height), 1, seriesColor(i))
				if height >= 14 {
					p.Text(label, float32(y+height/2), l.name, anchor, Styles{FontSize: 12})
				}
				y += height + gap
			}
		}
		for i, f := range flows {
			v := positive(f.Value)
			if v == 0 {
				continue
			}
			a, b := left[f.From], right[f.To]
			l, r := float32(a.offset), float32(b.offset)
			height := float32(v * scale)
			c := f.Color
			if c == "" {
				c = seriesColor(i)
			}
			q := p.Path()
			q.MoveTo(6, l)
			q.CubeTo(w*.5, l, w*.5, r, w-6, r)
			q.LineTo(w-6, r+height)
			q.CubeTo(w*.5, r+height, w*.5, l+height, 6, l+height)
			q.Close()
			q.Fill(Alpha(c, .32))
			a.offset += v * scale
			b.offset += v * scale
		}
	})
}
