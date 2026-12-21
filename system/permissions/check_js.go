package permissions

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/browser"
)

func Check(ctx context.Context, k Kind) (Status, error) {
	v, err := browser.Await(ctx, "permissionStatus", string(k))
	if err != nil {
		return Unknown, err
	}
	return Status(v.String()), nil
}
func requestExtra(ctx context.Context, k Kind) (Status, error) {
	_, err := browser.Await(ctx, "permissionExtra", string(k))
	if err != nil {
		return Unknown, err
	}
	return Granted, nil
}
