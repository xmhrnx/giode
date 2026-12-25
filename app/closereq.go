package app

// mayClose decides on a close the user asked for (Gio's ClosingEvent:
// the window's close button, Alt+F4, Cmd+W): OnCloseRequest may keep the
// window, and CloseToTray hides it instead.
func (a *App) mayClose() bool {
	return !a.vetoClose() && !a.hidesToTray()
}

// hidesToTray hides the window to the tray for a close, reporting false
// without CloseToTray and where the window can't be hidden: closing goes
// ahead there, or the window could never be closed.
func (a *App) hidesToTray() bool {
	if !a.closesToTray() {
		return false
	}
	a.HideWindow()
	return a.windowHidden.Load()
}

// vetoClose stops a close the user asked for when Config.OnCloseRequest
// is set and reports true; the handler then decides on the UI
// goroutine, closing (or hiding to the tray) when it says so. Closes the
// app makes itself (Close, Quit) aren't asked about.
func (a *App) vetoClose() bool {
	if a.quitting.Load() {
		return false
	}
	if a.cfg.NoClose {
		return true
	}
	if a.cfg.OnCloseRequest == nil {
		return false
	}
	if a.closeAsked.Swap(true) {
		return true // already asking
	}
	a.Post(func() {
		ok := a.cfg.OnCloseRequest()
		a.closeAsked.Store(false)
		if !ok || a.hidesToTray() {
			return
		}
		a.Close()
	})
	return true
}
