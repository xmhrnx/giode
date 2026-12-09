package box

import (
	"gioui.org/io/event"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements/internal/base"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// Layout lays out the content over the hit area.
func (p *Pressable) Layout(gtx layout.Context) layout.Dimensions {
	dims := p.layoutSelf(gtx)
	// A right-click or long-press anywhere on it opens its context menu.
	p.AnchorContext(gtx, dims.Size)
	return dims
}

// layoutSelf lays it out without its context menu area.
func (p *Pressable) layoutSelf(gtx layout.Context) layout.Dimensions {
	p.update(gtx)
	if p.st.Display == properties.DisplayNone {
		return layout.Dimensions{}
	}
	state := p.State()
	var content base.Element = Box(styles.Styles{})
	if p.content != nil {
		if c := p.content(state); c != nil {
			content = c
		}
	}
	if p.st != (styles.Styles{}) {
		content = Box(p.st, content)
	}

	base.TrackPosition(&p.origin)
	macro := op.Record(gtx.Ops)
	var dims layout.Dimensions
	if p.selectable && !p.draggable() {
		dims = content.Layout(gtx)
	} else {
		dims = kit.Unselectable(content.Layout)(gtx)
	}
	call := macro.Stop()
	p.size = dims.Size

	// Hit area first, content on top: interactive children win.
	if !p.disabled {
		cl := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
		semantic.Button.Add(gtx.Ops)
		if p.label != "" {
			semantic.LabelOp(p.label).Add(gtx.Ops)
		}
		event.Op(gtx.Ops, p)
		if p.hovered {
			cursor := p.st.Cursor
			if cursor == "" {
				cursor = p.cursor
			}
			if cursor == "" {
				cursor = properties.CursorPointer
			}
			cursor.CursorFor().Add(gtx.Ops)
		}
		kit.BlockDragHere(gtx)
		cl.Pop()
	} else {
		cl := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
		semantic.EnabledOp(false).Add(gtx.Ops)
		cl.Pop()
	}
	call.Add(gtx.Ops)
	if p.focusable && !p.disabled {
		// The keyboard's focus shows as a ring around it.
		kit.FocusRing(gtx, p, dims.Size, gtx.Dp(unit.Dp(p.st.BorderRadius)))
	}

	// Enclosing caches deliver input through the pass; without one
	// (or in an opaque subtree), stay live while interacting.
	if p.passFn == nil {
		p.passFn = p.pass
	}
	if !kit.HandleInput(p.passFn) && (p.hovered || p.pressed || p.focused || p.dragging) {
		kit.MarkLive()
	}
	if p.onClick != nil || p.onPrimary != nil || p.onDouble != nil || p.onSecondary != nil || p.onLongPress != nil || p.draggable() {
		// Only something that reacts to clicks is a button to
		// automation; a Pressable used just for hover state isn't.
		n := base.SemanticNode{Kind: base.SemanticButton, Label: p.label, Disabled: p.disabled, Focused: p.focused, Target: p}
		if p.semantics != nil && base.SemanticsEnabled() {
			p.semantics(&n)
		}
		base.RecordSemantic(gtx, n, dims.Size)
	}
	return dims
}
