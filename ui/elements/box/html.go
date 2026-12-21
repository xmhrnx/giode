package box

import (
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements/internal/base"
	"github.com/xmhrnx/giode/v2/ui/state"
)

// WebNode describes the element for HTML rendering.
func (b *BoxElement) WebNode() webdom.Node {
	st := b.resolveWidth(int(base.PxToDp(base.WindowSize().X)))
	if b.anim != nil || b.animKey != nil {
		gtx := layout.Context{Now: time.Now(), Ops: new(op.Ops)}
		if b.animKey != nil {
			st = animated(gtx, b.animKey, st)
			if a := base.Keyed(&animScope, b.animKey, func() *boxAnim { return new(boxAnim) }); a.running {
				state.RequestRedraw()
			}
		}
		if a := b.anim; a != nil {
			st = a.apply(gtx, st)
			if !a.paused && !a.done && !kit.ReducedMotion() {
				state.RequestRedraw()
			}
		}
	}
	attrs := map[string]any{"style": webdom.CSS(st, true)}
	if b.shared != "" {
		attrs["data-g-shared"] = b.shared
		attrs["data-g-duration"] = st.Transition.Duration.Milliseconds()
	}
	if b.key != "" {
		attrs["data-g-key"] = b.key
	}
	tag := "div"
	if b.press != nil {
		tag = "button"
		attrs["type"] = "button"
		attrs["onclick"] = b.press.Click
	}
	return webdom.Node{Tag: tag, Attrs: attrs, Children: []any{b.children}}
}

func (p *Pressable) WebNode() webdom.Node {
	n := webdom.El("div", webdom.Attrs{"style": webdom.CSS(p.st, true)})
	if p.content != nil {
		n = n.Add(p.content(PressState{Disabled: p.disabled}))
	}
	if p.onClick != nil || p.onPrimary != nil || p.onPress != nil {
		n.Tag = "button"
		n = n.With("type", "button").With("disabled", p.disabled).With("onclick", p.Click)
	}
	if p.label != "" {
		n = n.With("aria-label", p.label)
	}
	if p.onLongPress != nil {
		n = n.With("data-g-hold", true).With("onlongpress", func() { p.onLongPress(ClickEvent{Clicks: 1}) })
	}
	if p.onDouble != nil {
		n = n.With("ondblclick", func() { p.onDouble(ClickEvent{Clicks: 2}) })
	}
	if p.onSecondary != nil {
		n = n.With("oncontextmenu", func() { p.onSecondary(ClickEvent{Clicks: 1}) })
	}
	return n
}
