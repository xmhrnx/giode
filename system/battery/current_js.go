package battery

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/browser"
)

func Current(ctx context.Context) (Status, error) {
	b, err := browser.Await(ctx, "batteryState")
	if err != nil {
		return Status{}, err
	}
	return Status{Level: b.Get("level").Float(), Charging: b.Get("charging").Bool()}, nil
}
