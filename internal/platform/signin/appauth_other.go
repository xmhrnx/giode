//go:build !android && !darwin && !js

package signin

import (
	"context"
	"net/url"

	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/services/auth"
)

// OpenPage: the browser, which the caller opens.
func OpenPage(ctx context.Context, h platform.Host, u string) error { return platform.ErrNotSupported }

func Session(context.Context, platform.Host, string, string, bool) (*url.URL, error) {
	return nil, auth.ErrUnsupported
}
