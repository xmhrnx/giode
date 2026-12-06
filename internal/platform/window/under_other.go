//go:build !windows

package window

import (
	"image"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

// UnderTitleBarSupported is Windows'; macOS has its own way (an
// undecorated window that keeps its buttons) and Linux keeps its title
// bar.
func UnderTitleBarSupported() bool { return false }

// SetUnderTitleBar is Windows'.
func SetUnderTitleBar(h platform.Host) {}

// CaptionButtons is Windows'.
func CaptionButtons(h platform.Host) image.Rectangle { return image.Rectangle{} }
