//go:build ios || (!js && !windows && !linux && !darwin)

package battery

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func Current(context.Context) (Status, error) { return Status{}, platform.ErrNotSupported }
