// Package button provides a stateful clickable button component built
// on the stateless elements.
package button

import (
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"

	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/state"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

// Variant selects the button's visual style.
type Variant string

const (
	// VariantContained fills the button with Background (default theme.primary).
	VariantContained Variant = "contained"
	// VariantOutlined is transparent with a visible border, filling
	// faintly with the border color on hover/press.
	VariantOutlined Variant = "outlined"
	// VariantGhost is fully transparent at rest - only the label is
	// visible - filling faintly with Background on hover/press.
	VariantGhost Variant = "ghost"
)

// Button is a stateful clickable button. Create it once with New and
// lay it out every frame; label, styles and handler may change at any
// time.
type Button struct {
	// Contextual gives it a context menu (Context).
	elements.Contextual

	label       string
	st          styles.Styles
	variant     Variant
	onClick     func()
	activations uint64
	clickable   widget.Clickable
	// focusReq asks for keyboard focus next frame (Focus); hasFocus is
	// whether it had it last frame.
	focusReq, hasFocus bool
	pass               func(gtx layout.Context) bool

	icon, trailing elements.Element
	disabled       bool
	loading        bool

	// cache keeps the button's output between frames; see Layout.
	cache   *elements.MemoCache
	build   func() elements.Element
	watched elements.Watch[drawn]
}

// drawn is what a Button draws from its own fields.
type drawn struct {
	label             string
	st                styles.Styles
	variant           Variant
	disabled, loading bool
	icon, trailing    elements.Element
}

// CacheSafe reports whether the button can cache its output: its icons,
// if any, must be CacheSafe too.
func (b *Button) CacheSafe() bool {
	return (b.icon == nil || elements.IsCacheSafe(b.icon)) && (b.trailing == nil || elements.IsCacheSafe(b.trailing))
}

// watch is what the button draws from its own fields.
func (b *Button) watch() drawn {
	return drawn{b.label, b.st, b.variant, b.disabled, b.loading, b.icon, b.trailing}
}

// New returns a Button with the given label. The styles argument is
// optional.
func New(label string, st ...styles.Styles) *Button {
	b := &Button{label: label}
	if len(st) > 0 {
		b.st = st[0]
	}
	return b
}

// OnClick sets the handler invoked on every click. It returns b for
// chaining.
func (b *Button) OnClick(fn func()) *Button {
	b.onClick = fn
	return b
}

// Label replaces the button label. It returns b for chaining.
func (b *Button) Label(label string) *Button {
	b.label = label
	return b
}

// Variant sets the button's visual style (VariantContained, the
// default, VariantOutlined or VariantGhost). It returns b for
// chaining.
func (b *Button) Variant(v Variant) *Button {
	b.variant = v
	return b
}

// Styles replaces the button styles. It returns b for chaining.
func (b *Button) Styles(st styles.Styles) *Button {
	b.st = st
	return b
}

// Icon sets an element shown before the label, typically an icon.
// Icons that set no Color of their own follow the label color. It
// returns b for chaining; Icon(nil) removes it.
func (b *Button) Icon(el elements.Element) *Button {
	b.icon = el
	return b
}

// TrailingIcon sets an element shown after the label - a chevron, an
// external-link mark. It follows the label color like Icon. It returns
// b for chaining.
func (b *Button) TrailingIcon(el elements.Element) *Button {
	b.trailing = el
	return b
}

// Disabled dims the button and ignores input: no clicks, no hover,
// default cursor. It returns b for chaining.
func (b *Button) Disabled(v bool) *Button {
	b.disabled = v
	return b
}

// Loading shows a spinner in place of the icon and ignores clicks
// while v is true - for actions in progress. It returns b for
// chaining.
func (b *Button) Loading(v bool) *Button {
	b.loading = v
	return b
}

// IsDisabled reports whether the button is disabled.
func (b *Button) IsDisabled() bool { return b.disabled }

// IsLoading reports whether the button shows its loading state.
func (b *Button) IsLoading() bool { return b.loading }

// Click simulates a click programmatically. It does nothing while the
// button is disabled or loading.
func (b *Button) Click() {
	if b.disabled || b.loading {
		return
	}
	b.clickable.Click()
}

// inert reports whether input is ignored.
func (b *Button) inert() bool {
	return b.disabled || b.loading
}

// Activations counts accepted clicks, including keyboard activation. A
// surrounding control can observe these without replacing the user's handler.
func (b *Button) Activations() uint64 { return b.activations }

// update handles clicks, reporting whether the button was activated.
func (b *Button) update(gtx layout.Context) bool {
	if b.clickable.Clicked(gtx) && !b.inert() {
		b.activations++
		if b.onClick != nil {
			b.onClick()
		}
		// The handler may have changed state that this frame's view
		// already read before this click was processed (e.g. a
		// counter formatted into a Text earlier in the tree); request
		// another frame so the change shows up right away instead of
		// waiting for an unrelated event to trigger a repaint.
		kit.RequestFrame(gtx)
		return true
	}
	return false
}

// Layout lays out and updates the button. It replays the output
// recorded last time until its label, styles, state, hover or press,
// constraints or direction change.
func (b *Button) Layout(gtx layout.Context) layout.Dimensions {
	dims := b.layoutSelf(gtx)
	// A right-click or long-press anywhere on it opens its context menu.
	b.AnchorContext(gtx, dims.Size)
	return dims
}

// layoutSelf lays it out without its context menu area.
func (b *Button) layoutSelf(gtx layout.Context) layout.Dimensions {
	if b.focusReq {
		b.focusReq = false
		gtx.Execute(key.FocusCmd{Tag: &b.clickable})
	}
	if b.CacheSafe() {
		if b.cache == nil {
			b.cache = elements.NewMemoCache()
			uncached := elements.Raw(b.layoutUncached)
			b.build = func() elements.Element { return uncached }
			b.watched.Snap = b.watch
		}
		dims := b.cache.LayoutOwn(gtx, b.build, &b.watched)
		// The ring outside the cache: focus doesn't change what it drew.
		kit.FocusRing(gtx, &b.clickable, dims.Size, gtx.Dp(6))
		return dims
	}
	dims := b.layoutUncached(gtx)
	kit.FocusRing(gtx, &b.clickable, dims.Size, gtx.Dp(6))
	return dims
}

func (b *Button) layoutUncached(gtx layout.Context) layout.Dimensions {
	b.hasFocus = gtx.Focused(&b.clickable)
	if b.inert() {
		// No events reach a disabled or loading button.
		gtx = gtx.Disabled()
	}
	b.update(gtx)
	// On touch screens the hit area grows to 48dp around the visual.
	dims := b.clickable.Layout(gtx, kit.Unselectable(func(gtx layout.Context) layout.Dimensions {
		return elements.MinTouchTarget(gtx, b.layoutVisual)
	}))
	// Keep the button clickable even when an ancestor is a frameless
	// window's whole-window drag area (see the root package's
	// layoutDrag): without this, pressing the button would be
	// hijacked into a native window-move instead of a click.
	kit.BlockDrag(gtx, dims.Size)
	if b.pass == nil {
		b.pass = kit.ClickablePass(&b.clickable, func(gtx layout.Context) bool {
			if b.inert() {
				gtx = gtx.Disabled()
			}
			clicked := b.update(gtx)
			return clicked || b.focusReq || b.hasFocus != gtx.Focused(&b.clickable)
		})
	}
	if !kit.HandleInput(b.pass) && !b.inert() && (gtx.Source.Focused(&b.clickable) || b.clickable.Pressed()) {
		// Keyboard activation must reach the clickable even inside a
		// cached subtree.
		kit.MarkLive()
	}
	elements.RecordSemantic(gtx, elements.SemanticNode{Kind: elements.SemanticButton, Label: b.label, Disabled: b.inert(), Focused: gtx.Source.Focused(&b.clickable), Target: b}, dims.Size)
	return dims
}

// Focus gives the button keyboard focus on the next frame.
func (b *Button) Focus() {
	b.focusReq = true
	state.RequestRedraw()
}

// Focused reports whether the button had keyboard focus last frame.
func (b *Button) Focused() bool { return b.hasFocus }

// HasPercent reports whether the element needs its parent's full size.
func (b *Button) HasPercent(axis layout.Axis) bool { return b.st.HasPercent(axis) }
