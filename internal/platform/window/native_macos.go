//go:build darwin && !ios

package window

/*
#cgo CFLAGS: -fmodules -fobjc-arc -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <stdint.h>

void giodeHideWindow(uintptr_t view);
void giodeShowWindow(uintptr_t view);
void giodeHandleReopen(void);
void giodeMenuBarApp(void);
*/
import "C"

import (
	"image"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

// Init is Linux's.
func Init(transparent bool) {}

// MenuBarApp removes the Dock icon and app menu, before the app
// finishes launching.
func MenuBarApp() { C.giodeMenuBarApp() }

// Hide orders the window out.
func Hide(h platform.Host) bool {
	v := h.NativeHandle()
	if v == 0 {
		return false
	}
	C.giodeHideWindow(C.uintptr_t(v))
	return true
}

// Show orders a hidden window back in.
func Show(h platform.Host) {
	if v := h.NativeHandle(); v != 0 {
		C.giodeShowWindow(C.uintptr_t(v))
	}
}

// Raise reports false: raising goes through Gio here.
func Raise(h platform.Host) bool { return false }

// Shown sets up Dock re-opening once the window exists.
func Shown(h platform.Host) {
	if h.NativeHandle() != 0 {
		C.giodeHandleReopen()
	}
}

func boolC(b bool) C.int {
	if b {
		return 1
	}
	return 0
}

//export giodeFirstMouse
func giodeFirstMouse(view C.uintptr_t, x, y C.int) C.int {
	f := Hooks.FirstMouse
	return boolC(f != nil && f(uintptr(view), image.Pt(int(x), int(y))))
}

//export giodeReopen
func giodeReopen() {
	if Hooks.Reopen != nil {
		Hooks.Reopen()
	}
}
