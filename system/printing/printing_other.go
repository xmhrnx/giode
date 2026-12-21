//go:build !android && !darwin && !windows && !(linux && !android) && !js

package printing

import (
	"context"

	"github.com/xmhrnx/giode/v2"
)

const supported = false

func printFile(context.Context, *giode.App, string, Options) error { return giode.ErrNotSupported }
