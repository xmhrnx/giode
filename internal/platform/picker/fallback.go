//go:build !android && !ios && !js

package picker

import (
	"context"
	"io"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

// Desktops pick photos and media with the file picker.

func PickPhoto(ctx context.Context, h platform.Host, maxSide int, camera bool) (Photo, error) {
	return Photo{}, ErrUseFallback
}

func PickMedia(ctx context.Context, h platform.Host, limit int, photos, videos bool) ([]io.ReadCloser, error) {
	return nil, ErrUseFallback
}
