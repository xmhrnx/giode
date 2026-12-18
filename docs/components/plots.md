# Chart types

[Compare three charts in the gallery](#/gallery/breakdown). Series charts use the [chart engine](charts.md), including axis configuration, legends, selection and zoom where applicable. Use `Values` for categories and `Points` for numeric axes.

## Monthly totals

```gox tab="GOX"
series := []giode.ChartSeries{{Name: "Visits", Values: []float64{18, 27, 22}}}
visits := <barChart series={series} categories={"Jan", "Feb", "Mar"} title="Visits" />
```
```go tab="Go"
series := []giode.ChartSeries{{Name: "Visits", Values: []float64{18, 27, 22}}}
visits := giode.BarChart(series).Categories("Jan", "Feb", "Mar").Title("Visits")
```

For `BubbleChart`, set `ChartPoint.Size` to the relative bubble size. For `CompositeChart`, set each series' `Kind`. Pass row labels, column labels and a row-major slice of values to `MatrixChart` or `Heatmap`. Use `Sparkline` for a compact trend.

## Parts of a whole

```gox tab="GOX"
costs := []giode.ChartNode{
	{Label: "Transport", Children: []giode.ChartNode{
		{Label: "Rail", Value: 18}, {Label: "Road", Value: 12},
	}},
	{Label: "Rent", Value: 70},
}
spending := <treemap nodes={costs} />
```
```go tab="Go"
costs := []giode.ChartNode{
	{Label: "Transport", Children: []giode.ChartNode{
		{Label: "Rail", Value: 18}, {Label: "Road", Value: 12},
	}},
	{Label: "Rent", Value: 70},
}
spending := giode.Treemap(costs)
```

`Treemap` and `SunburstChart` sum positive leaf values. The specialized charts draw on a canvas. Pass a style to control size and include a text summary for readers who need the values. `SankeyChart` links two columns of categories with `Flow{From, To, Value, Color}` records.

## Constructor reference

Use the names below after `giode.` in Go or as case-insensitive GOX tags. The arguments follow Go order. In GOX use named properties, put content between the tags and supply `style` only when needed.

### Series and categories

| Constructor | Purpose |
| --- | --- |
| `AreaChart(series []ChartSeries)` | Plots filled series. |
| `BarChart(series []ChartSeries)` | Compare categories using vertical bars. |
| `LineChart(series []ChartSeries)` | Connect values in series order. |
| `ScatterChart(series []ChartSeries)` | Plot numeric pairs from ChartSeries.Points. |
| `BubbleChart(series []ChartSeries)` | Reads the relative radius from ChartPoint.Size. |
| `CompositeChart(series []ChartSeries)` | Combines series with different Kind values. |
| `PieChart(labels []string, values []float64)` | Show shares as wedges. |
| `DonutChart(labels []string, values []float64)` | Show shares around a central total. |
| `FunnelChart(labels []string, values []float64)` | Compare successive stages. |
| `BarsList(labels []string, values []float64)` | Draw horizontal bars with category labels. |
| `Heatmap(rows []string, columns []string, values [][]float64)` | Color a matrix of row and column values. |
| `MatrixChart(rows []string, columns []string, values [][]float64)` | Show a numeric matrix on the heatmap scale. |
| `GaugeChart(value float64, low float64, high float64)` | Show a value on a bounded arc. |

### Specialized charts

| Constructor | Purpose |
| --- | --- |
| `BulletChart(value float64, target float64, limit float64, st ...Styles)` | Compares a value with a target and three qualitative bands. |
| `CandlestickChart(candles []Candle, st ...Styles)` | Draws increasing and decreasing price bars with wicks. |
| `WaffleChart(values []float64, st ...Styles)` | Allocates a hundred cells in proportion to positive values. |
| `RadialBarChart(values []float64, st ...Styles)` | Shows concentric values relative to their maximum. |
| `RadarChart(labels []string, series []ChartSeries, st ...Styles)` | Compares series on equally spaced category axes. |
| `Treemap(nodes []ChartNode, st ...Styles)` | Subdivides each rectangle along its longest side. |
| `SunburstChart(nodes []ChartNode, st ...Styles)` | Draws each hierarchy level as a ring. |
| `SankeyChart(flows []Flow, st ...Styles)` | Groups flows at both ends and scales each ribbon by value. |
