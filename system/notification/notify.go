package notification

import (
	"context"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform/notify"
)

// ErrNotificationsOff is returned by Notify when the user turned the
// app's notifications off (or didn't allow them): giode.ErrNotificationsOff.
var ErrNotificationsOff = app.ErrNotificationsOff

// Notify shows a system notification with title and body - to tell
// the user a transfer arrived or a download finished. It works on
// Android, iOS, macOS, Windows, Linux and browsers with notification
// permission. On the web, call RequestPermission from a user gesture first.
//
// On Android 13 and later, iOS and macOS, the app needs the user's
// permission. The first Notify of a run asks for it when it's missing,
// and shows its notification if the user allows; after that Notify
// returns ErrNotificationsOff while notifications stay off (the user
// can turn them on in the system's settings for the app). To ask at a
// better moment, call RequestPermission. For actions, replies, images
// and channels, use Show. On iOS and macOS
// notifications show as banners while the app is in front too (the
// system hides them otherwise); macOS needs an app bundle (a giode
// build, not go run).
//
// It returns once the system took the notification, or after a moment
// while the permission prompt is still up.
func Notify(a *app.App, title, body string) error {
	return notify.Show(apphost.Of(a), title, body)
}

// RequestPermission asks the user to allow the app's
// notifications, where the platform asks (Android 13 and later, iOS,
// macOS and web browsers), and reports whether they're allowed. The system shows its
// prompt only while the user hasn't decided; later calls just report.
// It blocks until the user answers: call it from a goroutine. Elsewhere
// it reports true.
func RequestPermission(ctx context.Context, a *app.App) (bool, error) {
	return notify.RequestPermission(ctx, apphost.Of(a))
}
