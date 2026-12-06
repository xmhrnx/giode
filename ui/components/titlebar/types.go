// Package titlebar provides a custom window title bar - drag handle,
// title, optional icon and menus, and minimize/maximize/close buttons
// - for frameless windows that replace the operating system's own.

package titlebar

import (
	"gioui.org/layout"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"os"
	"runtime"
	"strings"

	"github.com/xmhrnx/giode/v2/ui/components/kit"
)

// Window is what a title bar controls. *giode.App implements it.
type Window interface {
	Minimize()
	ToggleMaximize()
	Close()
	Maximized() bool
	Focused() bool
}

// Fullscreener is a Window that can go full screen; *giode.App and
// *giode.PortalWindow are. With one, VariantMac's green button enters and
// leaves full screen, as on macOS, and Option-click zooms (maximizes)
// instead.
type Fullscreener interface {
	Fullscreen() bool
	SetFullscreen(on bool)
}

// Variant selects the look and button placement.
type Variant string

const (
	// VariantWindows places square minimize, maximize and close
	// buttons on the right; close turns red on hover. The default.
	VariantWindows Variant = "windows"
	// VariantMac places round close, minimize and maximize "traffic
	// light" buttons on the left and centers the title.
	VariantMac Variant = "mac"
	// VariantGNOME is a GNOME (libadwaita) header bar: taller, a bold
	// centered title, and round buttons on a light disc at the right.
	// GNOME shows only the close button by default; Hide(ButtonMinimize,
	// ButtonMaximize) matches that.
	VariantGNOME Variant = "gnome"
	// VariantKDE is a KDE Plasma (Breeze) title bar: a centered title
	// and minimize, maximize and close buttons at the right, as chevrons
	// and a cross, the close one turning red under the pointer.
	VariantKDE Variant = "kde"
)

// SystemVariant returns the variant of the platform the app runs on:
// VariantMac on macOS, VariantKDE in a KDE Plasma session on Linux and
// the BSDs, VariantGNOME in other Linux desktops, VariantWindows
// elsewhere.
func SystemVariant() Variant {
	switch runtime.GOOS {
	case "darwin", "ios":
		return VariantMac
	case "linux", "freebsd", "openbsd", "netbsd", "dragonfly":
		desktop := strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP") + ":" + os.Getenv("DESKTOP_SESSION"))
		if strings.Contains(desktop, "KDE") || strings.Contains(desktop, "PLASMA") {
			return VariantKDE
		}
		return VariantGNOME
	}
	return VariantWindows
}

// circular reports whether the variant has round buttons at the end of
// the row, as GNOME and KDE do.
func (v Variant) circular() bool { return v == VariantGNOME || v == VariantKDE }

// centered reports whether the variant centers the title over the bar.
func (v Variant) centered() bool { return v == VariantMac || v.circular() }

// TitlePlacement selects where the title goes.
type TitlePlacement uint8

const (
	// TitleAuto is the variant's own placement: before the leading
	// elements (menus) for VariantWindows, centered over the bar for
	// VariantMac.
	TitleAuto TitlePlacement = iota
	// TitleStart puts the title before the leading elements.
	TitleStart
	// TitleCenter centers the title in the space between the leading
	// and the trailing elements - after the menus - which stays a drag
	// area: the title doesn't take presses.
	TitleCenter
)

// Button identifies a window button.
type Button int

const (
	ButtonMinimize Button = iota
	ButtonMaximize
	ButtonClose
)

var (
	defaultBackground = "theme.surface"
	defaultText       = "theme.text"
	defaultInactive   = "theme.muted"
	closeHover        = "#e81123"
	closePressed      = "#f1707a"
	// Traffic light colors, indexed by Button.
	macColors = [3]string{ButtonMinimize: "#febc2e", ButtonMaximize: "#28c840", ButtonClose: "#ff5f57"}
	// Traffic light glyphs, shown while the group is hovered.
	macGlyphs = [3]kit.Glyph{ButtonMinimize: kit.GlyphMinus, ButtonMaximize: kit.GlyphPlus, ButtonClose: kit.GlyphClose}
)

// Flex marks a leading or trailing element as flexible: a tab strip, a
// search field. It's measured at its natural width, as the others are,
// but when the bar is too narrow for everything, it shrinks to the room
// left, down to min (120dp when 0), instead of going into the overflow
// button's panel; the other elements go there first. Elements that
// shrink well, as DocTabs does (its tabs narrow, then scroll), suit it.
//
//	bar.Leading(menus, titlebar.Flex(tabs, 0))
func Flex(el elements.Element, min unit.Dp) elements.Element {
	if min <= 0 {
		min = 120
	}
	return &flexElement{el: el, min: min}
}

// flexElement is an element Flex marked.
type flexElement struct {
	el  elements.Element
	min unit.Dp
	// max is the width it's given this frame, in pixels; 0 for its
	// natural width.
	max int
}

func (f *flexElement) Layout(gtx layout.Context) layout.Dimensions {
	if f.max > 0 && gtx.Constraints.Max.X > f.max {
		gtx.Constraints.Max.X = f.max
		gtx.Constraints.Min.X = min(gtx.Constraints.Min.X, f.max)
	}
	return f.el.Layout(gtx)
}
