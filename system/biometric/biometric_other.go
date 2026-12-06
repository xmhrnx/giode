//go:build !android && !darwin && !windows && !(linux && !android)

package biometric

import (
	"context"

	"github.com/xmhrnx/giode/v2"
)

const supported = false

func available() Kind { return None }

func authenticate(context.Context, *giode.App, Options) error { return giode.ErrNotSupported }
