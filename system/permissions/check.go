//go:build !js

package permissions

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

// Check returns the last request result in this process, or Unknown.
func Check(ctx context.Context, k Kind) (Status, error) {
	if err := ctx.Err(); err != nil {
		return Unknown, err
	}
	if v, ok := last.Load(k); ok {
		return v.(Status), nil
	}
	return Unknown, nil
}
func requestExtra(context.Context, Kind) (Status, error) { return Unknown, platform.ErrNotSupported }
