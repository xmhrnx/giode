package picker

import (
	"context"
	"io"

	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

func PickPhoto(ctx context.Context, h platform.Host, maxSide int, camera bool) (Photo, error) {
	photos, err := pickPhotos(ctx, maxSide, 1, camera)
	if err != nil {
		return Photo{}, err
	}
	return photos[0], nil
}

func PickPhotos(ctx context.Context, h platform.Host, maxSide, limit int) ([]Photo, error) {
	return pickPhotos(ctx, maxSide, limit, false)
}

func pickPhotos(ctx context.Context, maxSide, limit int, capture bool) ([]Photo, error) {
	values, err := browser.Await(ctx, "photos", maxSide, limit, capture)
	if err != nil {
		return nil, err
	}
	if values.Length() == 0 {
		return nil, platform.ErrCanceled
	}
	photos := make([]Photo, values.Length())
	for i := range photos {
		v := values.Index(i)
		photos[i] = Photo{Name: v.Get("name").String(), JPEG: browser.Copy(v.Get("bytes"))}
	}
	return photos, nil
}

func PickMedia(context.Context, platform.Host, int, bool, bool) ([]io.ReadCloser, error) {
	return nil, ErrUseFallback
}

func SaveToPhotos(ctx context.Context, path, mime, album string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := browser.Call("download", path, mime)
	return err
}
