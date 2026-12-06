package secure

import (
	"golang.org/x/sys/windows"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

var procSetWindowDisplayAffinity = windows.NewLazySystemDLL("user32.dll").NewProc("SetWindowDisplayAffinity")

// SetWindowDisplayAffinity's affinities.
const (
	wdaNone               = 0x00
	wdaMonitor            = 0x01
	wdaExcludeFromCapture = 0x11
)

// Supported reports whether windows can be kept out of captures.
const Supported = true

// Set sets the window's display affinity, on the window's thread. It
// returns at once: the window's thread may be waiting for the caller.
func Set(h platform.Host, on bool) {
	hwnd := h.NativeHandle()
	if hwnd == 0 {
		return
	}
	go h.RunOnWindow(func() {
		if err := setAffinity(hwnd, on); err != nil {
			logFailure(h, on, err)
		}
	})
}

// setAffinity excludes the window from captures, or includes it again.
func setAffinity(hwnd uintptr, on bool) error {
	if err := procSetWindowDisplayAffinity.Find(); err != nil {
		return err
	}
	affinity := uintptr(wdaNone)
	if on {
		affinity = wdaExcludeFromCapture
	}
	r, _, err := procSetWindowDisplayAffinity.Call(hwnd, affinity)
	if r != 0 {
		return nil
	}
	if !on {
		return err
	}
	// Windows before 10 version 2004 doesn't know
	// WDA_EXCLUDEFROMCAPTURE; WDA_MONITOR shows the window black in
	// captures instead.
	if r, _, err = procSetWindowDisplayAffinity.Call(hwnd, wdaMonitor); r == 0 {
		return err
	}
	return nil
}

// WatchCapture is iOS's: Windows reports no capture.
func WatchCapture(f func(captured bool)) {}

// Captured is iOS's: false.
func Captured() bool { return false }
