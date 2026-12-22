package location

import (
	"context"
	"time"

	"github.com/xmhrnx/giode/v2/internal/browser"
)

func Current(ctx context.Context) (Position, error) {
	v, err := browser.Await(ctx, "locate")
	if err != nil {
		return Position{}, err
	}
	return Position{v.Index(0).Float(), v.Index(1).Float(), v.Index(2).Float(), time.UnixMilli(int64(v.Index(3).Float()))}, nil
}
