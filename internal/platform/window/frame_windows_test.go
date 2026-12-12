package window

import (
	"image/color"
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Use a real hidden HWND so this also exercises the pre-ShowWindow path
// on Windows runners without bringing a test window to the foreground.
func TestNativeCaptionTransition(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, err := windows.UTF16PtrFromString("STATIC")
	if err != nil {
		t.Fatal(err)
	}
	const (
		overlapped = 0x00cf0000
		popup      = 0x80000000
		style      = ^uintptr(15)
	)
	hwnd, _, err := user32.NewProc("CreateWindowExW").Call(
		0, uintptr(unsafe.Pointer(class)), 0, overlapped,
		0, 0, 800, 600, 0, 0, 0, 0,
	)
	if hwnd == 0 {
		t.Fatalf("CreateWindowExW: %v", err)
	}
	defer user32.NewProc("DestroyWindow").Call(hwnd)
	if !hasCaption(hwnd) {
		t.Fatal("expected native caption on creation")
	}
	f := FrameStyle{Dark: 2, HasTitleBar: true, TitleBar: color.NRGBA{R: 18, G: 32, B: 45, A: 255}}
	if !PreFrame(hwnd, f, false) {
		t.Fatal("native frame unavailable before first show")
	}
	if visible, _, _ := procIsWindowVisible.Call(hwnd); visible != 0 {
		t.Fatal("applying the theme showed the window")
	}
	for _, mode := range []uintptr{popup, overlapped} {
		procSetWindowLongPtrW.Call(hwnd, style, mode)
		procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpFrameFlags)
		if hasCaption(hwnd) != (mode == overlapped) {
			t.Fatalf("wrong caption state for style %#x", mode)
		}
	}
	if windowsBuild() >= 22000 {
		var ref uint32
		result, _, _ := procDwmGetWindowAttribute.Call(
			hwnd, dwmwaCaptionColor, uintptr(unsafe.Pointer(&ref)), unsafe.Sizeof(ref),
		)
		if result == 0 && ref != 0x2d2012 {
			t.Errorf("caption lost its color after restoring from fullscreen: %#x", ref)
		}
	}
}
