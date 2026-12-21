package signin

import (
	"context"
	"errors"
	"net/url"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/services/auth"
)

func OpenPage(context.Context, platform.Host, string) error { return platform.ErrNotSupported }

func Session(ctx context.Context, _ platform.Host, authURL, _ string, ephemeral bool) (*url.URL, error) {
	if ephemeral {
		return nil, platform.ErrNotSupported
	}
	v, err := browser.Await(ctx, "login", authURL)
	if errors.Is(err, platform.ErrCanceled) {
		return nil, auth.ErrCanceled
	}
	if err != nil {
		return nil, err
	}
	return url.Parse(v.String())
}

func RedirectURL() string {
	loc := js.Global().Get("location")
	return loc.Get("origin").String() + loc.Get("pathname").String()
}
