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
		start := dom.DragStart{Start: func() {
			webSource = d
			if d.onStart != nil {
				d.onStart()
			}
		}}
		if d.export != nil {
			start.Export = func() (string, []string) { v := d.export(); return v.Text, v.Files }
		}
		n = n.With("ondragstart", dom.Bind(start, d.onStart != nil))
		n = n.With("ondragend", dom.Bind(func(effect string) {
			if webSource == d {
				webSource = nil
				if d.onEnd != nil {
					dropped := d.export != nil && effect != "" && effect != "none"
					d.onEnd(DragResult{Exported: dropped, Dropped: dropped, Cancelled: !dropped, Index: -1})
				}
			}
		}, d.onEnd != nil))
	}
	return n
}

func (t *DropTarget) WebNode() dom.Node {
	n := dom.El("div", nil, t.content(DropState{Index: -1}))
	if !t.disabled && t.onDrop != nil {
		n = n.With("ondrop", dom.Drop(func(value string, paths []string) bool {
			src := webSource
			var payload any
			if paths != nil {
				payload = Files{Paths: paths}
				src = nil
			} else if src != nil {
				payload = src.payload
			} else {
				return false
			}
			if !t.accepts(payload) {
				return false
			}
			webSource = nil
			idx, err := strconv.Atoi(value)
			if !t.list || err != nil {
				idx = -1
			}
			t.onDrop(DropEvent{Payload: payload, Source: src, Index: idx})
			if src != nil && src.onEnd != nil {
				src.onEnd(DragResult{Dropped: true, Target: t, Index: idx})
			}
			return true
		}))
	}
	return n
}

func (l *listItem) WebNode() dom.Node {
	return dom.El("div", dom.Attrs{"data-drop-index": l.index}, l.el)
}
