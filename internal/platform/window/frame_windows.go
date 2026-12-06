package window

import (
	"image/color"
	"unsafe"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

var (
	procDwmSetWindowAttribute        = dwmapi.NewProc("DwmSetWindowAttribute")
	procDwmExtendFrameIntoClientArea = dwmapi.NewProc("DwmExtendFrameIntoClientArea")
	procSendMessageW                 = user32.NewProc("SendMessageW")
	procGetForegroundWindow          = user32.NewProc("GetForegroundWindow")
	procIsWindowVisible              = user32.NewProc("IsWindowVisible")
)

const wmNCActivate = 0x0086

// DWM window attributes (dwmapi.h). Each needs a Windows version:
// dark mode Windows 10 20H1 (19 on earlier 10 builds), corners and
// colors Windows 11, backdrops Windows 11 22H2. Older ones refuse
// them, which leaves the frame as it was.
const (
	dwmwaUseImmersiveDarkModeOld = 19
	dwmwaUseImmersiveDarkMode    = 20
	dwmwaWindowCornerPreference  = 33
	dwmwaBorderColor             = 34
	dwmwaCaptionColor            = 35
	dwmwaTextColor               = 36
	dwmwaSystemBackdropType      = 38
	dwmColorDefault              = 0xFFFFFFFF
)

// ApplyFrame styles the window's native frame through DWM.
func ApplyFrame(h platform.Host, f FrameStyle, systemDark bool) {
	hwnd := h.NativeHandle()
	if hwnd == 0 || procDwmSetWindowAttribute.Find() != nil {
		return
	}
	set := func(attr uintptr, v uint32) bool {
		r, _, _ := procDwmSetWindowAttribute.Call(hwnd, attr, uintptr(unsafe.Pointer(&v)), 4)
		return r == 0
	}
	dark := f.Dark == 2 || f.Dark == 0 && systemDark
	b := uint32(0)
	if dark {
		b = 1
	}
	if !set(dwmwaUseImmersiveDarkMode, b) {
		set(dwmwaUseImmersiveDarkModeOld, b)
	}
	colorRef := func(c color.NRGBA, has bool) uint32 {
		if !has {
			return dwmColorDefault
		}
		return uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16
	}
	set(dwmwaCaptionColor, colorRef(f.TitleBar, f.HasTitleBar))
	set(dwmwaTextColor, colorRef(f.Text, f.HasText))
	set(dwmwaBorderColor, colorRef(f.Border, f.HasBorder))
	// DWM_WINDOW_CORNER_PREFERENCE: default, don't round, round, small.
	set(dwmwaWindowCornerPreference, [...]uint32{0, 2, 3, 1}[f.Corners&3])
	if f.Backdrop != 0 {
		// The material shows through the client area where the app
		// leaves it transparent: the frame extends over all of it.
		margins := [4]int32{-1, -1, -1, -1}
		procDwmExtendFrameIntoClientArea.Call(hwnd, uintptr(unsafe.Pointer(&margins)))
		MakeTransparent(h)
	}
	// DWM_SYSTEMBACKDROP_TYPE: auto, none, Mica, Acrylic, tabbed.
	set(dwmwaSystemBackdropType, [...]uint32{0, 2, 3, 4}[f.Backdrop&3])
	// Gio shows the window before giode gets its handle, so the frame is
	// already on screen in its default, light look. On its own goroutine:
	// the messages are sent to the window's thread, which may be waiting
	// for the caller.
	go refreshFrame(hwnd)
}

// refreshFrame has a shown window's frame drawn again with its current
// attributes. DWM applies dark mode and the caption colors to a visible
// window only when it next redraws the caption - on activation, or a
// resize - so until then the title bar stays as it was (white, at
// launch). The frame is recomputed, then the caption repainted by
// switching it to the other activation state and back.
func refreshFrame(hwnd uintptr) {
	if visible, _, _ := procIsWindowVisible.Call(hwnd); visible == 0 {
		return // drawn with the attributes when it's shown
	}
	procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpFrameFlags)
	active := uintptr(0)
	if fg, _, _ := procGetForegroundWindow.Call(); fg == hwnd {
		active = 1
	}
	procSendMessageW.Call(hwnd, wmNCActivate, active^1, 0)
	procSendMessageW.Call(hwnd, wmNCActivate, active, 0)
}

// FrameNeedsRefresh is macOS's: DWM keeps what was set.
const FrameNeedsRefresh = false
