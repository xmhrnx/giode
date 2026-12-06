//go:build darwin && !ios

package secure

/*
#cgo CFLAGS: -Werror -fmodules -fobjc-arc -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <stdint.h>

void giodeSetSharing(uintptr_t view, int hidden);
*/
import "C"

import "github.com/xmhrnx/giode/v2/internal/platform"

// Supported reports whether windows can be kept out of captures.
const Supported = true

// Set sets the window's sharingType (secure_macos.m), on the main
// thread.
func Set(h platform.Host, on bool) {
	v := h.NativeHandle()
	if v == 0 {
		return
	}
	hidden := C.int(0)
	if on {
		hidden = 1
	}
	C.giodeSetSharing(C.uintptr_t(v), hidden)
}

// WatchCapture is iOS's: macOS reports no capture.
func WatchCapture(f func(captured bool)) {}

// Captured is iOS's: false.
func Captured() bool { return false }
