//go:build !js && !linux

package sensors

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func Read(context.Context, Kind) (Sample, error) { return Sample{}, platform.ErrNotSupported }
