//go:build !android && !ios && !js

package speech

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func Listen(ctx context.Context, h platform.Host, lang string) (<-chan Result, error) {
	return nil, platform.ErrNotSupported
}
