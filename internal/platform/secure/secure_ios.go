//go:build ios

package secure

/*
#cgo CFLAGS: -Werror -fmodules -fobjc-arc -x objective-c
#cgo LDFLAGS: -framework UIKit
#include <stdint.h>

void giodeSetSecureView(uintptr_t controller, int on);
void giodeWatchCapture(void);
*/
import "C"

import (
	"sync"
	"sync/atomic"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

// Supported reports whether windows can be kept out of captures.
const Supported = true

// Set moves Gio's view into a secure text field's layer, or back
// (secure_ios.m), on the main thread. The view's handle is its view
// controller.
func Set(h platform.Host, on bool) {
	vc := h.NativeHandle()
	if vc == 0 {
		return
	}
	v := C.int(0)
	if on {
		v = 1
	}
	C.giodeSetSecureView(C.uintptr_t(vc), v)
}

var (
	captured  atomic.Bool
	captureMu sync.Mutex
	onCapture func(bool)
)

// WatchCapture calls f, on the main thread, when the screen starts or
// stops being recorded, mirrored or shared through AirPlay - and at
// once if it already is. Calling it again replaces f.
func WatchCapture(f func(captured bool)) {
	captureMu.Lock()
	onCapture = f
	captureMu.Unlock()
	C.giodeWatchCapture()
}

// Captured reports whether the screen is being recorded, mirrored or
// shared, as last reported to WatchCapture; false before it's called.
func Captured() bool { return captured.Load() }

//export giodeCaptureChanged
func giodeCaptureChanged(c C.int) {
	now := c != 0
	if captured.Swap(now) == now {
		return
	}
	captureMu.Lock()
	f := onCapture
	captureMu.Unlock()
	if f != nil {
		f(now)
	}
}
