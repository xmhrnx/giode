//go:build darwin && !ios

package window

/*
#cgo CFLAGS: -fmodules -fobjc-arc -x objective-c
#include <stdint.h>

void giodeApplyFrame(uintptr_t view, int dark, int hasBar, double r, double g, double b, int backdrop, int hideTitle, int underTitleBar);
*/
import "C"

import "github.com/xmhrnx/giode/v2/internal/platform"

// ApplyFrame styles the window's frame through AppKit: its appearance,
// a title bar in a color of its own (the window's background, under a
// transparent title bar), a hidden title, the window buttons over
// content under the title bar, and a vibrancy material behind the
// window's transparent parts. Title text and border colors and corners
// are Windows'.
func ApplyFrame(h platform.Host, f FrameStyle, systemDark bool) {
	v := h.NativeHandle()
	if v == 0 {
		return
	}
	b := func(on bool) C.int {
		if on {
			return 1
		}
		return 0
	}
	c := f.TitleBar
	C.giodeApplyFrame(C.uintptr_t(v), C.int(f.Dark), b(f.HasTitleBar),
		C.double(c.R)/255, C.double(c.G)/255, C.double(c.B)/255,
		C.int(f.Backdrop), b(f.HideTitle), b(f.UnderTitleBar))
}

// FrameNeedsRefresh: Gio resets the title bar's transparency, the
// title's visibility and the window buttons each time it configures
// the window, so the frame is applied again every frame (only what
// changed is set).
const FrameNeedsRefresh = true
