package virtuallist

import (
	"image"

	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

// NewGrid builds only the visible cells of a vertically scrolling grid.
// Each row fits as many minCellWidth dp columns as possible, at least one.
// The columns share the remaining width. Cells are square to within a pixel
// unless CellHeight sets a fixed height. Gap separates cells in both axes,
// and RowGap overrides the vertical gap. Overscan defaults to zero rows.
func NewGrid(count func() int, minCellWidth int, item func(int) elements.Element, st ...styles.Styles) *List {
	l := New(count, 0, item, st...)
	l.minCellWidth = unit.Dp(max(1, minCellWidth))
	l.overscan = 0
	return l
}

// CellHeight sets the grid's row height in dp. Zero restores square cells.
func (l *List) CellHeight(dp int) *List {
	l.itemH = unit.Dp(max(0, dp))
	return l
}

// Columns returns the column count at the last layout, or zero before layout.
func (l *List) Columns() int { return l.columns }

// One column with no gaps is the ordinary VirtualList layout. All indices
// (including focus, scrolling and VisibleRange) refer to items, not rows.
func (l *List) sizeCells(gtx layout.Context) {
	width := gtx.Constraints.Max.X
	height := max(1, gtx.Dp(l.itemH))
	cols := 1
	if l.minCellWidth > 0 {
		l.gap = max(0, gtx.Dp(unit.Dp(l.st.Gap)))
		l.rowGap = l.gap
		if l.st.RowGap > 0 {
			l.rowGap = gtx.Dp(unit.Dp(l.st.RowGap))
		}
		l.rtl = kit.RTL(gtx)
		minWidth := max(1, gtx.Dp(l.minCellWidth))
		cols = max(1, (width+l.gap)/(minWidth+l.gap))
		if l.itemH == 0 {
			height = max(1, (width+l.gap)/cols-l.gap)
		}
		// Keep the first visible item on screen when the window reflows.
		stride := height + l.rowGap
		if l.columns > 0 && (cols != l.columns || l.stride != stride) {
			l.offset = float32(l.first / cols * stride)
		}
	}
	l.columns, l.itemPx, l.stride = cols, height, height+l.rowGap
}

func (l *List) contentHeight() int {
	if l.n == 0 {
		return 0
	}
	return (l.n-1)/l.columns*l.stride + l.itemPx
}

// Divide the full row at column boundaries so rounding never accumulates.
func (l *List) cell(i, width int) image.Rectangle {
	col := i % l.columns
	span := width + l.gap
	left := col * span / l.columns
	right := (col+1)*span/l.columns - l.gap
	if l.rtl {
		left, right = width-right, width-left
	}
	y := i/l.columns*l.stride - int(l.offset)
	return image.Rect(left, y, right, y+l.itemPx)
}

func (l *List) itemAt(p image.Point, width int) int {
	if p.X < 0 || p.X >= width || p.Y < 0 || p.Y >= l.viewportH {
		return -1
	}
	x := p.X
	if l.rtl {
		x = width - 1 - x
	}
	// Invert the rounded column boundaries in cell, then reject gaps.
	col := ((x+1)*l.columns - 1) / (width + l.gap)
	i := (p.Y+int(l.offset))/l.stride*l.columns + col
	if i >= l.n || !p.In(l.cell(i, width)) {
		return -1
	}
	return i
}

// visibleItems excludes gaps, including a viewport entirely in a row gap.
func (l *List) visibleItems(width int) (int, int) {
	if l.n == 0 || width <= 0 || l.viewportH <= 0 {
		return 0, -1
	}
	y := int(l.offset)
	row := y / l.stride
	if y%l.stride >= l.itemPx {
		row++
	}
	end := (y+l.viewportH-1)/l.stride + 1
	return row * l.columns, min(l.n, end*l.columns) - 1
}
