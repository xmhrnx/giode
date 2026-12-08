package app

import (
	"gioui.org/app"

	"github.com/xmhrnx/giode/v2/internal/platform/giopatch"
	"github.com/xmhrnx/giode/v2/internal/platform/window"
)

// styleFrameEarly has new windows' frames styled before they're first
// shown, with giode's Gio patches: Gio shows a window before the view
// event hands giode its handle, so the title bar appeared white, then
// changed.
func (a *App) styleFrameEarly() {
	giopatch.OnWindowCreated(a.windowCreated)
}

// windowCreated styles the frame of the main window or a portal window
// Windows just created, still hidden. It runs on the window's thread.
func (a *App) windowCreated(w *app.Window, hwnd uintptr) {
	if w == a.window {
		if a.cfg.Frameless {
			return
		}
		a.uiMu.Lock()
		f := a.nativeFrame
		a.uiMu.Unlock()
		under := a.underTitleBar()
		if f == (NativeFrame{}) && !under {
			return
		}
		s := a.frameStyle(f, under)
		if window.PreFrame(hwnd, s, a.systemDark.Load()) {
			// Done: the view event has nothing to add or redraw.
			a.uiMu.Lock()
			a.frame.applied, a.frame.last = true, s
			a.uiMu.Unlock()
		}
		return
	}
	for _, p := range a.Portals() {
		if p.win != w {
			continue
		}
		if !p.osFrame {
			return
		}
		f := p.NativeFrame()
		if f == (NativeFrame{}) && !p.under {
			return
		}
		s := a.frameStyle(f, p.under)
		if window.PreFrame(hwnd, s, a.systemDark.Load()) {
			p.frameMu.Lock()
			p.frame.applied, p.frame.last = true, s
			p.frameMu.Unlock()
		}
		return
	}
}
