package window

import "image/color"

// FrameStyle is how the native window frame looks, resolved for the
// platform: see giode's NativeFrame.
type FrameStyle struct {
	// Dark is the frame's appearance: 0 the system's, 1 light, 2 dark.
	Dark int
	// TitleBar, Text and Border color the title bar, its title and the
	// window border; Has* says which are set.
	TitleBar, Text, Border          color.NRGBA
	HasTitleBar, HasText, HasBorder bool
	// Backdrop is the material behind the window's transparent parts:
	// 0 none, 1 Mica, 2 Acrylic, 3 tabbed (Mica Alt).
	Backdrop int
	// Corners is Windows 11's corner rounding: 0 the system's, 1
	// round, 2 small round, 3 square.
	Corners int
	// HideTitle hides the title text; UnderTitleBar keeps the window
	// buttons over content that extends under the title bar (macOS,
	// where the window is created undecorated for it).
	HideTitle, UnderTitleBar bool
}
