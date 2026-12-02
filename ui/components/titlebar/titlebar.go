// Package titlebar provides a custom window title bar - drag handle,
// title, optional icon and menus, and minimize/maximize/close buttons
// - for frameless windows that replace the operating system's own.

package titlebar

import (
	"image"

	"gioui.org/gesture"
	"gioui.org/io/key"
	"gioui.org/unit"
	"gioui.org/widget"
	"github.com/xmhrnx/giode/ui/elements"
	"github.com/xmhrnx/giode/ui/styles"
)

// TitleBar is a stateful custom title bar. Create it once with New and
// lay it out every frame at the top of the window:
//
//	bar := giode.TitleBar(app, "My app")
//	app.Run(func() giode.Element {
//		return giode.Stack(giode.Styles{Width: -1, Height: -1}, bar, content())
//	})
//
// Use it with Config{Frameless: true} (and without Draggable, so only
// the bar drags the window). The bar's empty space drags the window;
// on Windows it is also a real caption, so double-clicking maximizes
// and dragging to a screen edge snaps. Everything placed in it -
// buttons, menus - stays clickable.
type TitleBar struct {
	// Contextual gives it a context menu (Context).
	elements.Contextual

	win     Window
	title   string
	icon    elements.Element
	st      styles.Styles
	variant Variant
	height  unit.Dp

	placement TitlePlacement
	titleMax  unit.Dp

	leading, trailing []elements.Element

	hidden [3]bool
	// native leaves the window buttons to the system (NativeButtons).
	native  bool
	buttons [3]widget.Clickable
	onClose func() bool

	dbl gesture.Click

	// The overflow button, shown when the leading and trailing elements
	// don't all fit: it opens the ones left out in a panel.
	more     widget.Clickable
	moreOpen bool
	moreAt   image.Point
	outside  int
}

// New returns a title bar for win. The styles argument is optional:
// Background (default theme.surface), Color (title and glyphs, default
// theme.text), Height (default 36dp, 28dp for VariantMac), FontSize,
// FontWeight, Padding, BorderColor/BorderWidth (a line under the bar).
func New(win Window, title string, st ...styles.Styles) *TitleBar {
	t := &TitleBar{win: win, title: title, variant: VariantWindows}
	if len(st) > 0 {
		t.st = st[0]
	}
	return t
}

// Styles replaces the bar's styles (see New) - solid in a window, a
// transparent fade over fullscreen video. It returns t for chaining.
func (t *TitleBar) Styles(st styles.Styles) *TitleBar {
	t.st = st
	return t
}

// Title replaces the title. It returns t for chaining.
func (t *TitleBar) Title(title string) *TitleBar {
	t.title = title
	return t
}

// TitlePlacement sets where the title goes; see TitlePlacement. It
// returns t for chaining.
func (t *TitleBar) TitlePlacement(p TitlePlacement) *TitleBar {
	t.placement = p
	return t
}

// TitleMaxWidth caps the title's width (it ends in an ellipsis past
// it); 0, the default, lets it take the room there is. It returns t for
// chaining.
func (t *TitleBar) TitleMaxWidth(w unit.Dp) *TitleBar {
	t.titleMax = w
	return t
}

// placementFor returns the placement in effect.
func (t *TitleBar) placementFor() TitlePlacement {
	if t.placement != TitleAuto {
		return t.placement
	}
	if t.variant.centered() {
		return TitleAuto
	}
	return TitleStart
}

// Icon sets an element (typically an icon) shown before the title. It
// returns t for chaining.
func (t *TitleBar) Icon(icon elements.Element) *TitleBar {
	t.icon = icon
	return t
}

// Leading adds elements after the title - menus (File, Edit, ...),
// tabs, a search field. They stay clickable inside the drag area. It
// returns t for chaining.
func (t *TitleBar) Leading(els ...elements.Element) *TitleBar {
	t.leading = append(t.leading, els...)
	return t
}

// Trailing adds elements just before the window buttons - an account
// button, a theme switch. It returns t for chaining.
func (t *TitleBar) Trailing(els ...elements.Element) *TitleBar {
	t.trailing = append(t.trailing, els...)
	return t
}

// Variant sets the look and button placement. It returns t for
// chaining.
func (t *TitleBar) Variant(v Variant) *TitleBar {
	t.variant = v
	return t
}

// NativeButtons leaves the window buttons to the system, for a window
// whose content runs under its title bar (NativeFrame.ContentUnderTitleBar):
// the bar draws none of its own. On macOS it keeps room at its start
// for the traffic lights, lined up at its default height. On Windows it
// keeps the system buttons' place at its end clear (the system draws
// them where the view is transparent), is at least as tall as they are,
// and its empty parts are the window's caption: they drag the window,
// double-click to maximize and open the system menu. Elsewhere the
// native frame keeps its own title bar, and the bar is a toolbar under
// it. It returns t for chaining.
func (t *TitleBar) NativeButtons() *TitleBar {
	t.native = true
	return t
}

// Hide removes window buttons, e.g. Hide(ButtonMaximize) for a window
// that shouldn't be maximized. It returns t for chaining.
func (t *TitleBar) Hide(buttons ...Button) *TitleBar {
	for _, b := range buttons {
		if b >= 0 && int(b) < len(t.hidden) {
			t.hidden[b] = true
		}
	}
	return t
}

// OnClose sets a handler run when the close button is clicked; return
// false to keep the window open (to ask about unsaved changes, say).
// Otherwise the button then closes the window as the system's would:
// to the tray with Config.CloseToTray, else ending the app.
// It returns t for chaining.
func (t *TitleBar) OnClose(fn func() bool) *TitleBar {
	t.onClose = fn
	return t
}

// Press performs a window button's action, as a click would.
func (t *TitleBar) Press(b Button) { t.press(b, 0) }

// press performs a button's action for a click with mods held: on
// VariantMac the green button goes full screen, or with Option zooms.
func (t *TitleBar) press(b Button, mods key.Modifiers) {
	switch b {
	case ButtonMinimize:
		t.win.Minimize()
	case ButtonMaximize:
		if f, ok := t.fullscreener(); ok && !mods.Contain(key.ModAlt) {
			f.SetFullscreen(!f.Fullscreen())
			return
		}
		t.win.ToggleMaximize()
	case ButtonClose:
		if t.onClose != nil && !t.onClose() {
			return
		}
		// Close as the system's close button would: a window that closes
		// to the tray hides there (*giode.App's RequestClose).
		if r, ok := t.win.(interface{ RequestClose() }); ok {
			r.RequestClose()
		} else {
			t.win.Close()
		}
	}
}

// fullscreener returns the window's full-screen control when the green
// button enters full screen: VariantMac with a Window that can.
func (t *TitleBar) fullscreener() (Fullscreener, bool) {
	if t.variant != VariantMac {
		return nil, false
	}
	f, ok := t.win.(Fullscreener)
	return f, ok
}

func (t *TitleBar) barHeight() unit.Dp {
	if t.st.Height > 0 {
		return unit.Dp(t.st.Height)
	}
	switch t.variant {
	case VariantMac:
		return 28
	case VariantGNOME:
		return 46
	case VariantKDE:
		return 30
	}
	return 36
}

func (t *TitleBar) visible() []Button {
	var out []Button
	for _, b := range []Button{ButtonMinimize, ButtonMaximize, ButtonClose} {
		if !t.hidden[b] {
			out = append(out, b)
		}
	}
	return out
}
