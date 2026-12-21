//go:build (!js && !linux) || android

package location

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func Current(context.Context) (Position, error) { return Position{}, platform.ErrNotSupported }
