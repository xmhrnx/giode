package box

import (
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/xmhrnx/giode/v2/ui/elements/internal/base"
)

// boxBody lays out a clickable box's own content inside its Pressable.
type boxBody struct{ b *BoxElement }

// Layout resolves the box size and paints the background stack
// (shadow, fill, gradient, image, border) with the content replayed on
// top.
//
// A box with OnHover or OnClick is kept and laid out every frame as the
// same element; when all its content is CacheSafe it replays the output
// recorded last time until its hover or press state, its content's
// state, its constraints or its direction change.
func (b *BoxElement) Layout(gtx layout.Context) layout.Dimensions {
	if b.breakpoints != nil {
		st := b.resolveWidth(int(base.PxToDp(base.WindowSize().X)))
		if st != b.st {
			b.st = st
			if b.cache != nil {
				b.cache.Invalidate()
			}
		}
	}
	if b.shared != "" && !base.Measuring() {
		dims := b.layoutShared(gtx)
		b.AnchorContext(gtx, dims.Size)
		return dims
	}
	if p := b.st.Position; p.StickyTop() || p.StickyStart() {
		return b.layoutSticky(gtx)
	}
	dims := b.layoutSelf(gtx)
	// A right-click or long-press anywhere on it opens its context menu.
	b.AnchorContext(gtx, dims.Size)
	return dims
}

// layoutSelf lays it out without its context menu area.
func (b *BoxElement) layoutSelf(gtx layout.Context) layout.Dimensions {
	if (b.hover != nil || b.press != nil) && b.anim == nil && b.CacheSafe() {
		if b.cache == nil {
			b.cache = base.NewMemoCache()
			cached := base.Element(boxUncached{b})
			b.cachedBuild = func() base.Element { return cached }
		}
		// No watch: a box's fields don't change once built.
		return b.cache.LayoutOwn(gtx, b.cachedBuild, nil, b.stretchX, b.stretchY)
	}
	return b.layoutUncached(gtx)
}

// boxUncached lays the box out without its cache.
type boxUncached struct{ b *BoxElement }

func (u boxUncached) Layout(gtx layout.Context) layout.Dimensions { return u.b.layoutUncached(gtx) }

func (b *BoxElement) layoutUncached(gtx layout.Context) layout.Dimensions {
	if b.press != nil {
		// OnClick: the Pressable lays the box out over its hit area.
		b.press.cursor = b.st.Cursor
		b.press.content = func(PressState) base.Element { return boxBody{b} }
		return b.press.Layout(gtx)
	}
	return b.layoutBody(gtx)
}

func (bb boxBody) Layout(gtx layout.Context) layout.Dimensions { return bb.b.layoutBody(gtx) }

// layoutSticky lays a sticky box out into a recording for the
// enclosing Scroll to paint (see base.StickyItem), keeping its place in
// the flow; outside a Scroll it paints as usual.
func (b *BoxElement) layoutSticky(gtx layout.Context) layout.Dimensions {
	it := &base.StickyItem{Top: b.st.Position.StickyTop(), Start: b.st.Position.StickyStart()}
	it.TopOffset, it.StartOffs = gtx.Dp(unit.Dp(b.st.Top)), gtx.Dp(unit.Dp(b.st.Left))
	base.TrackPosition(&it.At)
	it.Track = base.TrackChild()
	macro := op.Record(gtx.Ops)
	dims := b.layoutSelf(gtx)
	b.AnchorContext(gtx, dims.Size)
	it.Call = macro.Stop()
	it.Track.End()
	it.Size = dims.Size
	if !base.AddSticky(it) {
		it.Call.Add(gtx.Ops)
	}
	return dims
}
