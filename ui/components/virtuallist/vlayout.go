// Package virtuallist provides a vertical list that only builds the
// rows in or near its viewport, so it handles any number of items at a
// constant cost per frame.

package virtuallist

import (
	"image"

	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/elements/dnd"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// Layout lays out the visible rows.
func (l *List) Layout(gtx layout.Context) layout.Dimensions {
	dims := l.layoutSelf(gtx)
	// A right-click or long-press anywhere on it opens its context menu.
	l.AnchorContext(gtx, dims.Size)
	return dims
}

// layoutSelf lays it out without its context menu area.
func (l *List) layoutSelf(gtx layout.Context) layout.Dimensions {
	// Handles its input without an input pass; see kit.OpaqueInput.
	kit.OpaqueInput()
	viewport := gtx.Constraints.Max
	if viewport.X >= 1e6 {
		viewport.X = gtx.Constraints.Min.X
	}
	if viewport.Y >= 1e6 {
		// Unbounded height (e.g. inside a Scroll): show a screenful.
		viewport.Y = max(gtx.Constraints.Min.Y, gtx.Dp(400))
	}
	gtx.Constraints = layout.Exact(viewport)
	l.viewportH = viewport.Y
	l.sizeCells(gtx)
	l.n = 0
	if l.count != nil {
		l.n = max(0, l.count())
	}
	if l.focusIdx >= l.n {
		l.focusIdx = l.n - 1
	}

	l.handleKeys(gtx)
	l.resolveScroll()

	defer clip.Rect{Max: viewport}.Push(gtx.Ops).Pop()
	if bg := properties.CalcColor(l.st.Background); bg.A > 0 {
		paint.Fill(gtx.Ops, bg)
	}

	// Wheel and touch scrolling, plus press-to-focus, beneath the rows
	// so interactive rows keep priority.
	kit.BlockDragHere(gtx)
	l.scroll.Add(gtx.Ops)
	ps := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &l.focusIdx)
	event.Op(gtx.Ops, l)
	ps.Pop()
	l.offset = l.clamp(l.offset)
	if dnd.Dragging() {
		// A drag near an edge scrolls toward it.
		shown := image.Rectangle{Min: l.vclip.Origin, Max: l.vclip.Origin.Add(l.vclip.Size)}
		room := dnd.Room{Up: l.offset > 0, Down: l.offset < l.maxOffset()}
		if d := dnd.AutoScroll(gtx, l, shown, room); d.Y != 0 {
			l.offset = l.clamp(l.offset + float32(d.Y))
		}
	}
	dist := l.scroll.Update(gtx.Metric, gtx.Source, gtx.Now, gesture.Vertical,
		pointer.ScrollRange{},
		pointer.ScrollRange{Min: -int(l.offset), Max: int(l.maxOffset() - l.offset)})
	if dist != 0 {
		l.offset = l.clamp(l.offset + float32(dist))
	}
	l.gest.Track(&l.scroll, dist)
	if dist != 0 || l.scroll.State() != gesture.StateIdle {
		kit.MarkLive()
	}

	l.first, l.last = l.visibleItems(viewport.X)
	extra := l.overscan * l.columns
	from, to := max(0, l.first-extra), min(l.n-1, l.last+extra)
	if viewport.X <= 0 || viewport.Y <= 0 {
		to = -1
	}
	focusColor := l.st.BorderColor
	if focusColor == "" {
		focusColor = defaultFocus
	}
	popSem := elements.PushSemanticScroll(l)
	popClip := elements.PushVisibleClip(&l.vclip)
	l.vclip.Size = viewport
	for i := from; i <= to; i++ {
		cell := l.cell(i, viewport.X)
		off := op.Offset(cell.Min).Push(gtx.Ops)
		pop := elements.PushOffset(cell.Min)
		if l.focused && i == l.focusIdx {
			paint.FillShape(gtx.Ops, properties.CalcColor(focusColor), clip.Rect{Max: cell.Size()}.Op())
		}
		l.layoutItem(gtx, i, cell.Size())
		pop()
		off.Pop()
	}
	popClip()
	popSem()
	if l.focused {
		kit.MarkLive()
	}

	atEnd := l.n > 0 && l.last >= l.n-1
	if atEnd && !l.wasAtEnd && l.onReachEnd != nil {
		l.onReachEnd()
	}
	l.wasAtEnd = atEnd

	l.bar.Layout(gtx, viewport, l.contentHeight(), &l.offset, l.st.ScrollBar)
	kit.NoteFocusable(l)
	elements.RecordSemantic(gtx, elements.SemanticNode{Kind: elements.SemanticScroll, Target: l}, viewport)
	return layout.Dimensions{Size: viewport}
}

func (l *List) layoutItem(gtx layout.Context, i int, size image.Point) {
	if l.item == nil {
		return
	}
	el := l.item(i)
	if el == nil {
		return
	}
	gtx.Constraints = layout.Exact(size)
	if l.minCellWidth > 0 {
		// A thumbnail that paints past its bounds must not overlap adjacent cells.
		defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	}
	el.Layout(gtx)
}
