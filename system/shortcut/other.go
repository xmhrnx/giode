//go:build !((cgo && ((linux && !android) || (darwin && !ios))) || windows)

package shortcut

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func register(context.Context, []string, func()) (func(), error) {
	return nil, platform.ErrNotSupported
}
