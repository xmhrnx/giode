package app

import (
	"runtime"

	"github.com/xmhrnx/giode/internal/platform/window"
	"github.com/xmhrnx/giode/ui/styles/properties"
)

// NativeFrame styles the operating system's own window frame - its
// title bar and border - through the platform's API, for an app that
// keeps the native frame but wants it to match the app. Set it as
// Config.NativeFrame, or change it with App.SetNativeFrame. The zero
// value leaves the system's frame as it is, and a setting a platform
// or its version lacks is left out there:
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
//	| ContentUnderTitleBar | –                        | ✓                            | –                     |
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
	// ContentUnderTitleBar extends the app's view under a transparent
	// title bar that keeps only the native window buttons (macOS), as
	// Safari and Finder do: lay out a TitleBar with NativeButtons at the
	// top of the view for the title, tabs and drag area. Elsewhere the
	// window keeps its native title bar. It's read when the window is
	// created.
	ContentUnderTitleBar bool
}

// FrameAppearance is whether a native frame is light or dark.
type FrameAppearance uint8

const (
	// FrameAppearanceSystem follows the system's light or dark setting.
	FrameAppearanceSystem FrameAppearance = iota
	// FrameAppearanceLight and FrameAppearanceDark force one.
	FrameAppearanceLight
	FrameAppearanceDark
	// FrameAppearanceTheme follows the app's theme mode.
	FrameAppearanceTheme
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

// SetNativeFrame changes the native frame's style; see NativeFrame.
// ContentUnderTitleBar only takes effect when the window is created.
// Safe from any goroutine.
func (a *App) SetNativeFrame(f NativeFrame) {
	a.uiMu.Lock()
	a.nativeFrame = f
	a.frameApplied = false
	a.uiMu.Unlock()
	a.invalidate()
}

// NativeFrame returns the native frame's style.
func (a *App) NativeFrame() NativeFrame {
	a.uiMu.Lock()
	defer a.uiMu.Unlock()
	return a.nativeFrame
}

// underTitleBar reports whether the window is created undecorated for
// NativeFrame.ContentUnderTitleBar, which only macOS has.
func (a *App) underTitleBar() bool {
	return runtime.GOOS == "darwin" && !a.cfg.Frameless && a.cfg.NativeFrame.ContentUnderTitleBar
}

// frameStyle resolves f for the platform.
func (a *App) frameStyle(f NativeFrame) window.FrameStyle {
	s := window.FrameStyle{
		Backdrop:      int(f.Backdrop),
		Corners:       int(f.Corners),
		HideTitle:     f.HideTitle,
		UnderTitleBar: a.underTitleBar(),
	}
	switch f.Appearance {
	case FrameAppearanceSystem:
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

// updateNativeFrame applies the native frame's style when it, or the
// theme it follows, changed; on macOS, every frame, as Gio resets parts
// of it when it configures the window. The frame loop calls it.
func (a *App) updateNativeFrame() {
	if a.cfg.Frameless {
		return
	}
	a.uiMu.Lock()
	f := a.nativeFrame
	applied := a.frameApplied
	a.uiMu.Unlock()
	if f == (NativeFrame{}) && !a.underTitleBar() {
		return
	}
	s := a.frameStyle(f)
	if applied && s == a.frameLast && !window.FrameNeedsRefresh {
		return
	}
	if a.NativeHandle() == 0 {
		return
	}
	window.ApplyFrame(a.host(), s, a.systemDark.Load())
	a.uiMu.Lock()
	a.frameApplied = true
	a.uiMu.Unlock()
	a.frameLast = s
}
