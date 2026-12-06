package secure

import (
	"context"
	"errors"

	"gioui.org/app"

	"github.com/xmhrnx/giode/v2/internal/mobile"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

// Supported reports whether windows can be kept out of captures.
const Supported = true

// Set sets or clears FLAG_SECURE on the activity's window, on the main
// thread. It returns at once: the main thread may be waiting for the
// caller.
func Set(h platform.Host, on bool) {
	go func() {
		err := platform.OnAndroidMain(context.Background(), h, func(view uintptr) error {
			return mobile.SetSecureWindow(app.JavaVM(), view, on)
		})
		if err != nil && !errors.Is(err, platform.ErrNotSupported) {
			logFailure(h, on, err)
		}
	}()
}

// WatchCapture is iOS's: Android reports no capture.
func WatchCapture(f func(captured bool)) {}

// Captured is iOS's: false.
func Captured() bool { return false }
