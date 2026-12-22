//go:build !((linux && !android) || windows || (darwin && cgo && !ios) || (js && wasm))

package bluetooth

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func scan(context.Context, []string, func(Device) bool) error { return platform.ErrNotSupported }
