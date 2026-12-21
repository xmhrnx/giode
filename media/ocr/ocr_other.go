//go:build !android && !darwin && !(linux && !android) && !windows && !js

package ocr

import (
	"context"

	"github.com/xmhrnx/giode/v2"
)

const supported = false

func recognize(context.Context, []byte, Options) ([]byte, error) {
	return nil, giode.ErrNotSupported
}
