package app

import (
	"image"
	"image/color"
	"runtime"

	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/internal/platform/window"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// NativeFrame styles the operating system's own window frame - its
// title bar and border - through the platform's API, for an app that
// keeps the native frame but wants it to match the app. Set it as
// Config.NativeFrame, or change it with App.SetNativeFrame. A zero
// Config.NativeFrame selects ThemedFrame. Use FrameAppearanceSystem
// alone to leave the colors to the system. Unsupported fields are ignored.
//
//	giode.Config{NativeFrame: giode.NativeFrame{
//		Appearance: giode.FrameAppearanceTheme, // dark with the app's dark theme
//		TitleBar:   "theme.surface",
//		Backdrop:   giode.FrameBackdropMica,
//	}}
//
// For a frame drawn entirely by the app, set Config.Frameless and lay
// out a TitleBar instead; NativeFrame doesn't apply to a frameless
// window.
//
//	| Setting              | Windows                  | macOS                        | Linux (X11)           |
//	| -------------------- | ------------------------ | ---------------------------- | --------------------- |
//	| Appearance           | 10 (20H1) and 11         | ✓                            | GNOME's window manager |
//	| TitleBar             | 11                       | ✓ (a transparent title bar)  | –                     |
//	| TitleText, Border    | 11                       | –                            | –                     |
//	| Backdrop             | 11 (22H2)                | ✓ (vibrancy)                 | –                     |
//	| Corners              | 11                       | –                            | –                     |
//	| HideTitle            | –                        | ✓                            | –                     |
//	| ContentUnderTitleBar | 11 (22H2)                | ✓                            | –                     |
type NativeFrame struct {
	// Appearance makes the frame light or dark: FrameAppearanceSystem
	// (the default) follows the system's setting, FrameAppearanceTheme
	// the app's theme mode (SetMode, FollowSystemTheme).
	Appearance FrameAppearance
	// TitleBar colors the title bar, TitleText its title and Border the
	// window's border. Theme tokens follow the theme. "" leaves the
	// system's color.
	TitleBar, TitleText, Border properties.Color
	// Backdrop fills the window behind its transparent parts with a
	// system material, which shows where the app's Background and
	// drawing leave the window transparent: set Background to "" or a
	// translucent color (Transparent is implied).
	Backdrop FrameBackdrop
	// Corners chooses how Windows 11 rounds the window's corners.
	Corners FrameCorners
	// HideTitle hides the title text in the title bar (macOS); the
	// window keeps its title for the Dock, the window switcher and
	// Mission Control.
	HideTitle bool
	// ContentUnderTitleBar extends the app's view under the title bar,
	// which keeps only the system's window buttons, drawn and handled by
	// the system: the traffic lights on macOS, as Safari and Finder do;
	// minimize, maximize (with Windows 11's snap layouts) and close on
	// Windows 11 22H2 and later, with the window's backdrop (Mica unless
	// Backdrop says otherwise) behind them. Lay out a TitleBar with
	// NativeButtons at the top of the view for the title, tabs and the
	// drag area. Elsewhere (Linux, older Windows) the window keeps its
	// title bar. It's read when the window is created.
	ContentUnderTitleBar bool
}

// FrameAppearance is whether a native frame is light or dark.
type FrameAppearance uint8

const (
	// A partial style with no appearance uses system appearance.
	frameAppearanceUnset FrameAppearance = iota
	// FrameAppearanceLight and FrameAppearanceDark force one.
	FrameAppearanceLight
	FrameAppearanceDark
	// FrameAppearanceTheme follows the app's theme mode.
	FrameAppearanceTheme
	// FrameAppearanceSystem explicitly requests the system appearance.
	FrameAppearanceSystem
)

// FrameBackdrop is a system material behind a window's transparent
// parts.
type FrameBackdrop uint8

const (
	FrameBackdropNone FrameBackdrop = iota
	// FrameBackdropMica is Windows 11's Mica, tinted by the desktop
	// wallpaper, for a main window; macOS's under-window material.
	FrameBackdropMica
	// FrameBackdropAcrylic is Windows 11's Acrylic, a blur of what's
	// behind the window, for transient windows; macOS's popover material.
	FrameBackdropAcrylic
	// FrameBackdropTabbed is Windows 11's Mica Alt, for windows with
	// tabs in the title bar; macOS's sidebar material.
	FrameBackdropTabbed
)

// FrameCorners is how Windows 11 rounds a window's corners.
type FrameCorners uint8

const (
	// FrameCornersDefault lets the system decide.
	FrameCornersDefault FrameCorners = iota
	FrameCornersRound
	FrameCornersRoundSmall
	FrameCornersSquare
)

// ThemedFrame colors the operating system's own title bar, text and
// border from the active palette. It leaves the buttons and layout to
// the OS. Customize individual fields on the returned value.
func ThemedFrame() NativeFrame {
	return NativeFrame{
		Appearance: FrameAppearanceTheme,
		TitleBar:   "theme.titlebar",
		TitleText:  "theme.titletext",
		Border:     "theme.frameborder",
	}
}

// SetNativeFrame changes the native frame's style; see NativeFrame.
// ContentUnderTitleBar only takes effect when the window is created.
// Portal windows that follow the main window's frame change with it.
// Safe from any goroutine.
func (a *App) SetNativeFrame(f NativeFrame) {
	a.uiMu.Lock()
	a.nativeFrame = f
	a.frame.applied = false
	a.uiMu.Unlock()
	a.invalidate()
	for _, w := range a.Portals() {
		w.frameChanged()
	}
}

// NativeFrame returns the native frame's style.
func (a *App) NativeFrame() NativeFrame {
	a.uiMu.Lock()
	defer a.uiMu.Unlock()
	return a.nativeFrame
}

// underTitleBar reports whether the window was configured to draw
// content behind native caption buttons on this system.
func (a *App) underTitleBar() bool {
	return underTitleBarHere() && !a.cfg.Frameless && a.cfg.NativeFrame.ContentUnderTitleBar
}

// underTitleBarHere reports whether this system can run a window's
// content under its title bar: macOS, and Windows 11 22H2 and later.
func underTitleBarHere() bool {
	return runtime.GOOS == "darwin" || window.UnderTitleBarSupported()
}

// frameState is what was last applied to a window's native frame.
type frameState struct {
	// applied is false until the style is applied, and after it
	// changes; guarded by the owner's lock.
	applied bool
	// last is what was applied; the frame loop's.
	last window.FrameStyle
}

// frameStyle resolves f for the platform; under is whether the window
// was created with its content under the title bar.
func (a *App) frameStyle(f NativeFrame, under bool) window.FrameStyle {
	s := window.FrameStyle{
		Backdrop:      int(f.Backdrop),
		Corners:       int(f.Corners),
		HideTitle:     f.HideTitle,
		UnderTitleBar: under,
	}
	if under && runtime.GOOS == "windows" && s.Backdrop == 0 {
		// Behind the caption buttons, which DWM draws where the view is
		// clear: Mica, as Windows 11's own apps have.
		s.Backdrop = int(FrameBackdropMica)
	}
	switch f.Appearance {
	case frameAppearanceUnset, FrameAppearanceSystem:
		// macOS and Linux frames follow the system by themselves;
		// Windows' stays light unless told.
		if runtime.GOOS == "windows" {
			s.Dark = 1
			if a.systemDark.Load() {
				s.Dark = 2
			}
		}
	case FrameAppearanceLight:
		s.Dark = 1
	case FrameAppearanceDark:
		s.Dark = 2
	case FrameAppearanceTheme:
		s.Dark = 1
		if properties.CurrentMode() == properties.ModeDark {
			s.Dark = 2
		}
	}
	if f.TitleBar != "" {
		s.TitleBar, s.HasTitleBar = properties.CalcColor(f.TitleBar), true
	}
	if f.TitleText != "" {
		s.Text, s.HasText = properties.CalcColor(f.TitleText), true
	}
	if f.Border != "" {
		s.Border, s.HasBorder = properties.CalcColor(f.Border), true
	}
	return s
}

// updateNativeFrame applies the main window's native frame style; see
// applyFrame. The frame loop calls it.
func (a *App) updateNativeFrame() {
	if a.cfg.Frameless {
		return
	}
	a.uiMu.Lock()
	f := a.nativeFrame
	applied := a.frame.applied
	a.uiMu.Unlock()
	if a.applyFrame(a.host(), f, a.underTitleBar(), applied, &a.frame.last) {
		a.uiMu.Lock()
		a.frame.applied = true
		a.uiMu.Unlock()
	}
}

// applyFrame applies f to the window h when it, or the theme it
// follows, changed since last; on macOS, every frame, as Gio resets
// parts of it when it configures the window. It reports whether it
// applied it.
func (a *App) applyFrame(h platform.Host, f NativeFrame, under, applied bool, last *window.FrameStyle) bool {
	s := a.frameStyle(f, under)
	if applied && s == *last && !window.FrameNeedsRefresh {
		return false
	}
	if h.NativeHandle() == 0 {
		return false
	}
	window.ApplyFrame(h, s, a.systemDark.Load())
	*last = s
	return true
}

// fillExcept fills a window of size with c, but for hole, where the
// system draws over the view and needs it clear.
func fillExcept(ops *op.Ops, c color.NRGBA, size image.Point, hole image.Rectangle) {
	hole = hole.Intersect(image.Rectangle{Max: size})
	if hole.Empty() {
		paint.Fill(ops, c)
		return
	}
	for _, r := range []image.Rectangle{
		{Max: image.Pt(size.X, hole.Min.Y)},
		{Min: image.Pt(0, hole.Min.Y), Max: image.Pt(hole.Min.X, hole.Max.Y)},
		{Min: image.Pt(hole.Max.X, hole.Min.Y), Max: image.Pt(size.X, hole.Max.Y)},
		{Min: image.Pt(0, hole.Max.Y), Max: size},
	} {
		if !r.Empty() {
			paint.FillShape(ops, c, clip.Rect(r).Op())
		}
	}
}

// captionAt reports whether p, in client pixels, is on the title bar of
// the window whose native handle is hwnd: Windows hit-tests a window
// whose content runs under its title bar with it.
func (a *App) captionAt(hwnd uintptr, p image.Point) bool {
	hit := func(areas *[]elements.CaptionRect) bool {
		return areas != nil && elements.CaptionHit(*areas, p)
	}
	if hwnd == a.NativeHandle() {
		return hit(a.captionAreas.Load())
	}
	for _, w := range a.Portals() {
		if w.nativeView.Load() == hwnd {
			return hit(w.captionAreas.Load())
		}
	}
	return false
}
