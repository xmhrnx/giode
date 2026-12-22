package notify

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

func RequestPermission(ctx context.Context, h platform.Host) (bool, error) {
	v, err := browser.Await(ctx, "notificationPermission")
	return v.Truthy(), err
}

func Show(h platform.Host, title, body string) error {
	return Send(title, map[string]any{"body": body})
}

func Send(title string, opts map[string]any) error {
	ok, err := browser.Await(context.Background(), "notify", title, opts)
	if err == nil && !ok.Truthy() {
		return platform.ErrNotificationsOff
	}
	return err
}

func AskOnce(h platform.Host) {}
