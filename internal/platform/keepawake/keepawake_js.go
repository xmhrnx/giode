//go:build js

package keepawake

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

func Haptic(h platform.Host, kind int) { browser.Call("vibrate", kind) }

func KeepScreenOn(ctx context.Context, h platform.Host, on bool) error {
	_, err := browser.Await(ctx, "wake", on)
	return err
}

func KeepAlive(h platform.Host, reason string, onStart func()) (func(), error) {
	return func() {}, platform.ErrNotSupported
}
