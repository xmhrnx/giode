package window

import (
	"image"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

// Content under the title bar on Windows: the window keeps its native
// frame, and with it the system's minimize, maximize and close buttons
// (snap layouts included), sizing and moving, while the app's view
// covers the caption:
//
//   - WM_NCCALCSIZE gives the caption to the client area: the frame
//     keeps its left, right and bottom resize borders, and a maximized
//     window keeps its top inset, which would otherwise be off screen.
//   - DwmExtendFrameIntoClientArea extends the frame into the client
//     area, where DWM still draws the caption buttons, under the app's
//     pixels: the app leaves their place transparent, and the window's
//     backdrop (Mica by default) shows behind them.
//   - WM_NCHITTEST goes to DwmDefWindowProc first, which answers over
//     the buttons (HTMAXBUTTON, for snap layouts), then is the top
//     resize edge along the top, the caption (HTCAPTION: dragging,
//     double-click to maximize, the system menu) over the app's title
//     bar where Hooks.CaptionAt says so, and the client area elsewhere.
//
// It needs Windows 11, where the place behind the buttons shows the
// window's backdrop; elsewhere UnderTitleBarSupported reports false and
// the window keeps its title bar.

var (
	procDwmDefWindowProc       = dwmapi.NewProc("DwmDefWindowProc")
	procGetSystemMetricsForDpi = user32.NewProc("GetSystemMetricsForDpi")
	procIsZoomed               = user32.NewProc("IsZoomed")
	procClientToScreen         = user32.NewProc("ClientToScreen")
	procScreenToClient         = user32.NewProc("ScreenToClient")
	procGetClientRect          = user32.NewProc("GetClientRect")
	procRtlGetNtVersionNumbers = windows.NewLazySystemDLL("ntdll.dll").NewProc("RtlGetNtVersionNumbers")
	underWindowsBuild          atomic.Uint32
)

const (
	wmSize              = 0x0005
	wmGetTitleBarInfoEx = 0x033F
	wmNCCalcSize        = 0x0083
	wmNCHitTest         = 0x0084
	wmActivate          = 0x0006
	wmDPIChanged        = 0x02E0
	wmStyleChanged      = 0x007D

	htClient      = 1
	htCaption     = 2
	htTop         = 12
	htTopLeft     = 13
	htTopRight    = 14
	smCxFrame     = 32
	smCyFrame     = 33
	smCyCaption   = 4
	smCxPadded    = 92
	swpFrameFlags = 0x0001 | 0x0002 | 0x0004 | 0x0010 | 0x0020 // NOSIZE NOMOVE NOZORDER NOACTIVATE FRAMECHANGED

	dwmwaCaptionButtonBounds = 5
)

// windowsBuild is Windows' build number.
func windowsBuild() uint32 {
	if b := underWindowsBuild.Load(); b != 0 {
		return b
	}
	var major, minor, build uint32
	if procRtlGetNtVersionNumbers.Find() == nil {
		procRtlGetNtVersionNumbers.Call(uintptr(unsafe.Pointer(&major)), uintptr(unsafe.Pointer(&minor)), uintptr(unsafe.Pointer(&build)))
	}
	build &= 0xFFFF
	underWindowsBuild.Store(build)
	return build
}

// UnderTitleBarSupported reports whether the window's content can run
// under its title bar: Windows 11 22H2, whose backdrops show behind the
// caption buttons.
func UnderTitleBarSupported() bool { return windowsBuild() >= 22621 }

// dpiOf is the window's DPI, 96 at 100% scaling.
func dpiOf(hwnd uintptr) uintptr {
	if procGetDpiForWindow.Find() == nil {
		if dpi, _, _ := procGetDpiForWindow.Call(hwnd); dpi != 0 {
			return dpi
		}
	}
	return 96
}

// metric is a system metric at the window's DPI.
func metric(hwnd, index uintptr) int32 {
	v, _, _ := procGetSystemMetricsForDpi.Call(index, dpiOf(hwnd))
	return int32(v)
}

// frameY is the frame's height above the client area of a normal
// window: its resize border and padding.
func frameY(hwnd uintptr) int32 { return metric(hwnd, smCyFrame) + metric(hwnd, smCxPadded) }

// extendFrame extends DWM's frame over the whole client area: DWM draws
// the caption buttons at its top, and the window's backdrop wherever the
// view is clear, as ApplyFrame's backdrops do.
func extendFrame(hwnd uintptr) {
	margins := [4]int32{-1, -1, -1, -1}
	procDwmExtendFrameIntoClientArea.Call(hwnd, uintptr(unsafe.Pointer(&margins)))
}

// A fullscreen popup has no native caption. DWM can still report
// the previous button bounds during a transition. Don't reserve them
// or turn application clicks into caption drags until WS_CAPTION returns.
func hasCaption(hwnd uintptr) bool {
	const gwlStyle = ^uintptr(15) // GWL_STYLE
	const wsCaption = 0x00C00000
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlStyle)
	return style&wsCaption == wsCaption
}

// underProc handles the messages of a window whose content runs under
// its title bar; it reports whether it handled msg.
func underProc(t *dropTarget, hwnd, msg, wparam, lparam uintptr) (uintptr, bool) {
	if !hasCaption(hwnd) {
		return 0, false
	}
	// Maximize and restore change the client origin relative to DWM.
	// Refresh once per transition, including a restore without activation.
	const sizeRestored, sizeMaximized = 0, 2
	if msg == wmSize && (wparam == sizeRestored || wparam == sizeMaximized) {
		maximized := wparam == sizeMaximized
		if maximized != t.maximized {
			t.maximized = maximized
			extendFrame(hwnd)
		}
	}
	// Keep Windows in charge of the buttons, including snap layouts.
	var res uintptr
	handled, _, _ := procDwmDefWindowProc.Call(hwnd, msg, wparam, lparam, uintptr(unsafe.Pointer(&res)))
	if handled != 0 && (msg != wmNCHitTest || isCaptionButton(res)) {
		return res, true
	}
	switch msg {
	case wmNCCalcSize:
		if wparam == 0 {
			return 0, false
		}
		// rgrc[0] is the window's proposed rectangle; the default
		// handling makes it the client area, inside the frame.
		rc := (*[4]int32)(*(*unsafe.Pointer)(unsafe.Pointer(&lparam)))
		top := rc[1]
		procCallWindowProcW.Call(t.oldProc, hwnd, msg, wparam, lparam)
		rc[1] = top
		if zoomed, _, _ := procIsZoomed.Call(hwnd); zoomed != 0 {
			// A maximized window reaches past the screen by its frame.
			rc[1] += frameY(hwnd)
		}
		return 0, true
	case wmNCHitTest:
		if handled == 0 {
			res, _, _ = procCallWindowProcW.Call(t.oldProc, hwnd, msg, wparam, lparam)
			if isCaptionButton(res) {
				return res, true
			}
		}
		p := [2]int32{int32(int16(lparam)), int32(int16(lparam >> 16))}
		screenX := int(p[0])
		if ok, _, _ := procScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&p))); ok == 0 {
			return res, true
		}
		point := image.Pt(int(p[0]), int(p[1]))
		border := frameY(hwnd)
		// DWM can report HTCLIENT or HTCAPTION over the buttons after a
		// maximize. Check the same client strip we left transparent before
		// letting the resize edge or the app's drag region claim it.
		if p[1] >= 0 && p[1] < 2*border+metric(hwnd, smCyCaption) && point.In(captionBounds(hwnd)) {
			if hit := nativeButtonAt(hwnd, screenX); hit != 0 {
				return hit, true
			}
			return htClient, true
		}
		if res != htClient {
			return res, true
		}
		if zoomed, _, _ := procIsZoomed.Call(hwnd); zoomed == 0 && p[1] < border {
			// The top resize edge, which the client area now covers.
			var rc [4]int32
			procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
			corner := metric(hwnd, smCxFrame) + metric(hwnd, smCxPadded)
			switch {
			case p[0] < corner:
				return htTopLeft, true
			case p[0] >= rc[2]-corner:
				return htTopRight, true
			}
			return htTop, true
		}
		if Hooks.CaptionAt != nil && Hooks.CaptionAt(hwnd, point) {
			return htCaption, true
		}
		return htClient, true
	case wmActivate, wmDPIChanged, wmStyleChanged:
		extendFrame(hwnd)
	}
	return 0, false
}

// CaptionButtons returns where the system draws the window's caption
// buttons, in client pixels; empty unless its content runs under its
// title bar.
func CaptionButtons(h platform.Host) image.Rectangle {
	hwnd := h.NativeHandle()
	if hwnd == 0 {
		return image.Rectangle{}
	}
	dropMu.Lock()
	t := dropWindows[hwnd]
	under := t != nil && t.under
	dropMu.Unlock()
	if !under || !hasCaption(hwnd) {
		return image.Rectangle{}
	}
	return captionBounds(hwnd)
}

// captionBounds is shared by paint and hit testing. Never reuse the
// previous frame's origin across maximize, restore or a monitor change.
func captionBounds(hwnd uintptr) image.Rectangle {
	var b, win [4]int32
	if r, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaCaptionButtonBounds, uintptr(unsafe.Pointer(&b)), unsafe.Sizeof(b)); r != 0 {
		return image.Rectangle{}
	}
	// The bounds are relative to the window's rectangle: move them to
	// the client area's.
	if b[2] <= b[0] || b[3] <= b[1] {
		return image.Rectangle{}
	}
	if ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&win))); ok == 0 {
		return image.Rectangle{}
	}
	var origin [2]int32
	if ok, _, _ := procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&origin))); ok == 0 {
		return image.Rectangle{}
	}
	offset := image.Pt(int(origin[0]-win[0]), int(origin[1]-win[1]))
	return clientCaptionBounds(image.Rect(int(b[0]), int(b[1]), int(b[2]), int(b[3])), offset)
}

// nativeButtonAt runs on the window thread. Use the system's individual
// screen-space rectangles for X, since the buttons need not be equally
// wide. DWM's client strip already established the visible Y range.
func nativeButtonAt(hwnd uintptr, screenX int) uintptr {
	var info titleBarInfoEx
	info.size = uint32(unsafe.Sizeof(info))
	procDefWindowProcW.Call(hwnd, wmGetTitleBarInfoEx, 0, uintptr(unsafe.Pointer(&info)))
	return info.hit(screenX)
}
