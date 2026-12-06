// Package secure keeps the app's windows out of screenshots, screen
// recordings and screen sharing (giode.Config.SecureWindow):
//
//   - Android: FLAG_SECURE on the activity's window, which also blanks
//     the app switcher's thumbnail.
//   - Windows: SetWindowDisplayAffinity with WDA_EXCLUDEFROMCAPTURE
//     (Windows 10 2004 on; earlier versions show the window black,
//     WDA_MONITOR).
//   - macOS: NSWindow.sharingType = NSWindowSharingNone.
//   - iOS, which has no API for it: Gio's view is drawn inside the
//     layer of a secure text field, which iOS leaves out of captures,
//     and WatchCapture reports when the screen is recorded or mirrored.
//
// Linux and the web have no way to do it: Set does nothing there.
package secure

import "github.com/xmhrnx/giode/v2/internal/platform"

// logFailure logs that the window couldn't be kept out of captures.
func logFailure(h platform.Host, on bool, err error) {
	if on {
		h.Logf(platform.Warning, "giode: SecureWindow: the window couldn't be kept out of screenshots: %v", err)
	} else {
		h.Logf(platform.Warning, "giode: SecureWindow: the window couldn't be let back into screenshots: %v", err)
	}
}
