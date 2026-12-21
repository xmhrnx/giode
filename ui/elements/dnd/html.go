package dnd

import (
	"fmt"
	"strconv"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

var webSource *Draggable

func (d *Draggable) WebNode() dom.Node {
	n := dom.El("div", dom.Attrs{"draggable": fmt.Sprint(!d.disabled), "aria-label": d.label}, d.content(DragState{}))
	if !d.disabled {
		n = n.With("ondragstart", dom.Bind(func() {
			webSource = d
			if d.onStart != nil {
				d.onStart()
			}
		}, d.onStart != nil))
		n = n.With("ondragend", dom.Bind(func() {
			if webSource == d {
				webSource = nil
				if d.onEnd != nil {
					d.onEnd(DragResult{Cancelled: true, Index: -1})
				}
			}
		}, d.onEnd != nil))
	}
	return n
}

func (t *DropTarget) WebNode() dom.Node {
	n := dom.El("div", nil, t.content(DropState{Index: -1}))
	if !t.disabled && t.onDrop != nil {
		n = n.With("ondrop", func(value string) {
			src := webSource
			if src == nil || t.accept != nil && !t.accept(src.payload) {
				return
			}
			webSource = nil
			idx, err := strconv.Atoi(value)
			if !t.list || err != nil {
				idx = -1
			}
			t.onDrop(DropEvent{Payload: src.payload, Source: src, Index: idx})
			if src.onEnd != nil {
				src.onEnd(DragResult{Dropped: true, Target: t, Index: idx})
			}
		})
	}
	return n
}

func (l *listItem) WebNode() dom.Node {
	return dom.El("div", dom.Attrs{"data-drop-index": l.index}, l.el)
}
