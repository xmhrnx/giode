// Package iconbutton provides a stateful clickable icon-only button
// built on the stateless elements.

package iconbutton

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
)

// Button is a stateful clickable icon-only button. Create it once with
// New and lay it out every frame; the icon, styles and handler may
// change at any time.
type Button struct {
	// Contextual gives it a context menu (Context).
	elements.Contextual

	icon        elements.Element
	st          styles.Styles
	variant     Variant
	onClick     func()
	activations uint64
	clickable   widget.Clickable
	pass        func(gtx layout.Context) bool
	label       string
}

// New returns a Button laying out icon. The styles argument is
// optional: Background is the fill. Color is inherited by unstyled
// icons and tints the hover and press of the transparent variants.
func New(icon elements.Element, st ...styles.Styles) *Button {
	b := &Button{icon: icon}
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

// Icon replaces the icon. It returns b for chaining.
func (b *Button) Icon(icon elements.Element) *Button {
	b.icon = icon
	return b
}

// Styles replaces the button styles. It returns b for chaining.
func (b *Button) Styles(st styles.Styles) *Button {
	b.st = st
	return b
}

// Variant sets the button's visual style (VariantContained, the
// default, VariantOutlined or VariantGhost). It returns b for
// chaining.
func (b *Button) Variant(v Variant) *Button {
	b.variant = v
	return b
}

// Label sets the accessible name reported to automation (the
// semantic tree, the MCP server), since the button shows no text. It
// returns b for chaining.
func (b *Button) Label(label string) *Button {
	b.label = label
	return b
}

// Click simulates a click programmatically.
func (b *Button) Click() {
	b.clickable.Click()
}

// Activations counts accepted clicks, including keyboard activation. A
// surrounding control can observe these without replacing the user's handler.
func (b *Button) Activations() uint64 { return b.activations }

// update handles clicks, reporting whether the button was activated.
func (b *Button) update(gtx layout.Context) bool {
	if b.clickable.Clicked(gtx) {
		b.activations++
		if b.onClick != nil {
			b.onClick()
		}
		// The handler may have changed state that this frame's view
		// already read before this click was processed; request
		// another frame so the change shows up right away instead of
		// waiting for an unrelated event to trigger a repaint.
		kit.RequestFrame(gtx)
		return true
	}
	return false
}

// Unstyled icon buttons fill with the theme's primary color.
var defaultBackground = "theme.primary"
