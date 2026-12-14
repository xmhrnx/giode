# Progress

Stateless determinate bar. Build it every frame.

```go
giode.Progress(0.35)
```

| Argument | Description |
| --- | --- |
| `value` | Progress in [0, 1]. |
| `st` | Optional styles. |

## Styles

| Property | Role |
| --- | --- |
| `Color` | Solid fill underneath the gradient, default `theme.primary`. |
| `BackgroundGradient` | Linear gradient across the filled portion. |
| `Background` | Track, default `theme.border`. |
| `Height` | Bar height; defaults to 8dp. |

The bar expands to the available width.

## Gradient fill

The gradient stretches across the current fill. At 35% progress both colors
appear within the first 35% of the bar. The remaining track keeps its
`Background` color. The fill starts on the right in right-to-left layouts.

```gox tab="GOX"
bar := <progress value={0.35} style={{BackgroundGradient: "90, #2563eb, #14b8a6"}} />
```
```go tab="Go"
bar := giode.Progress(0.35, giode.Styles{
	BackgroundGradient: giode.Linear(90, "#2563eb", "#14b8a6"),
})
```

## Hover

Chain `OnHover` to restyle the bar while the pointer is over it (create it once and
reuse it, like any element with hover styles):

```go
bar := giode.Progress(0.35).OnHover(giode.Styles{
	Color: "#60a5fa",
})
```

See [Hover](../elements.md#hover) for the full mechanism.
