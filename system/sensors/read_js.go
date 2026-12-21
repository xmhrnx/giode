package sensors

import (
	"context"
	"time"

	"github.com/xmhrnx/giode/v2/internal/browser"
)

func Read(ctx context.Context, kind Kind) (Sample, error) {
	v, err := browser.Await(ctx, "sensorSample", string(kind))
	if err != nil {
		return Sample{}, err
	}
	return Sample{X: v.Index(0).Float(), Y: v.Index(1).Float(), Z: v.Index(2).Float(), At: time.Now()}, nil
}
