# LazyGrid

Use `LazyGrid` for galleries with many items. It scrolls vertically and builds
only the cells that intersect the viewport. Create the grid once and give it a
bounded area, for example the remaining space below a toolbar.

```gox tab="GOX"
grid := <lazyGrid
	count={func() int { return len(photos) }}
	minCellWidth={160}
	item={func(i int) giode.Element { return thumbnail(photos[i]) }}
	style={{Gap: 8, RowGap: 12}}
	onReachEnd={loadMore}
/>
```
```go tab="Go"
grid := giode.LazyGrid(
	func() int { return len(photos) },
	160,
	func(i int) giode.Element { return thumbnail(photos[i]) },
	giode.Styles{Gap: 8, RowGap: 12},
).OnReachEnd(loadMore)
```

## Sizing

The grid fits as many columns as possible and shares extra width between them.
At 496dp, three 160dp cells and two 8dp gaps fit across the row. Narrower than
160dp, the grid shows one cell at the available width. The last row uses the
same column widths as the others. In a right-to-left layout, the first item
sits on the right.

Cells default to squares, with at most a pixel of rounding. For rectangular
thumbnails, set `cellHeight={120}` in GOX or call `CellHeight(120)` in Go.
`Gap` applies in both directions and a positive `RowGap` overrides the
vertical spacing. All these sizes are in dp.

## Scrolling and state

- `Columns()` reports the column count after layout. When the width changes,
  the grid keeps the first visible item in view.
- `VisibleRange()` returns the first and last visible **item indices**, inclusive.
  An empty viewport has a last index smaller than its first.
- `ScrollToIndex(i, giode.ScrollAlignCenter)` centers the item's row on the
  next frame. The other [VirtualList alignments](virtuallist.md#methods) work too.
- `overscan={1}` builds one extra row above and below the viewport. The default
  is zero. `onReachEnd` fires when the last row enters the viewport.
- Arrow keys move between cells. Enter calls `onActivate` with the focused
  item index. `BorderColor` sets the focus highlight and `ScrollBar` styles
  the scrollbar.

The count and item functions run on the UI goroutine. Keep image loading out
of the item function. Cache thumbnails by ID, and use [Keyed](virtuallist.md#per-row-state)
for controls that need to retain state while off screen.
