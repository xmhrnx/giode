package files

import (
	"context"
	"errors"
	"fmt"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform/picker"
)

// PickPhotos lets the user pick several photos at once, up to limit (0
// for as many as the picker allows), and returns them in the order
// picked, each as an upright JPEG scaled to opts.MaxSide. On Android it
// uses the system photo picker (Android 13+, or the image picker
// before that); on iOS PHPicker (iOS 14+); on desktops an image file
// picker. opts.Source must be PhotoLibrary. It returns ErrCanceled
// when the user picks none.
func PickPhotos(ctx context.Context, a *app.App, opts PhotoOptions, limit int) ([]app.PickedFile, error) {
	if opts.Source == Camera {
		return nil, app.ErrNotSupported
	}
	ps, err := picker.PickPhotos(ctx, apphost.Of(a), opts.MaxSide, limit)
	if errors.Is(err, picker.ErrUseFallback) {
		return photosFromFiles(ctx, a, opts, limit)
	}
	if err != nil {
		return nil, err
	}
	files := make([]app.PickedFile, len(ps))
	for i, p := range ps {
		files[i] = jpegFile(p.Name, p.JPEG)
	}
	return files, nil
}

// photosFromFiles is PickPhotos through the file picker.
func photosFromFiles(ctx context.Context, a *app.App, opts PhotoOptions, limit int) ([]app.PickedFile, error) {
	files, err := Pick(ctx, a, PickOptions{Multiple: true, Types: []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}})
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(files) > limit {
		for _, f := range files[limit:] {
			f.Close()
		}
		files = files[:limit]
	}
	var out []app.PickedFile
	for i, f := range files {
		data, err := picker.ToJPEG(f, opts.MaxSide)
		f.Close()
		if err != nil {
			for _, rest := range files[i+1:] {
				rest.Close()
			}
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		out = append(out, jpegFile(f.Name, data))
	}
	if len(out) == 0 {
		return nil, ErrCanceled
	}
	return out, nil
}
