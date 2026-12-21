// Package permissions provides a common permission vocabulary. Request is
// explicit. Check never displays a prompt.
package permissions

import (
	"context"
	"runtime"
	"sync"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/internal/platform/shell"
	"github.com/xmhrnx/giode/v2/media/audio"
	"github.com/xmhrnx/giode/v2/media/camera"
	"github.com/xmhrnx/giode/v2/system/notification"
)

type Kind string

const (
	Camera        Kind = "camera"
	Microphone    Kind = "microphone"
	Notifications Kind = "notifications"
	Location      Kind = "geolocation"
	ClipboardRead Kind = "clipboard-read"
)

type Status string

const (
	Unknown Status = "unknown"
	Granted Status = "granted"
	Denied  Status = "denied"
	Prompt  Status = "prompt"
)

var last sync.Map

func Request(ctx context.Context, a *app.App, k Kind) (Status, error) {
	if err := ctx.Err(); err != nil {
		return Unknown, err
	}
	var ok bool
	var err error
	switch k {
	case Camera:
		ok, err = camera.RequestPermission(ctx, a)
	case Microphone:
		ok, err = audio.RequestPermission(ctx, a)
	case Notifications:
		ok, err = notification.RequestPermission(ctx, a)
	default:
		return requestExtra(ctx, k)
	}
	if err != nil {
		return Unknown, err
	}
	s := Denied
	if ok {
		s = Granted
	}
	last.Store(k, s)
	return s, nil
}

// OpenSettings opens the OS privacy panel where an app is allowed to do so.
func OpenSettings(ctx context.Context, a *app.App) error {
	uri := map[string]string{"darwin": "x-apple.systempreferences:com.apple.preference.security?Privacy", "ios": "app-settings:", "windows": "ms-settings:privacy"}[runtime.GOOS]
	if uri == "" {
		return platform.ErrNotSupported
	}
	return shell.OpenURL(ctx, apphost.Of(a), uri)
}
