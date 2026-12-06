package files

import (
	"context"
	"errors"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform/picker"
)

// MediaOptions configures PickMedia.
type MediaOptions struct {
	// Limit caps how many items the user can pick; 0 allows as many as
	// the picker does.
	Limit int
	// Photos and Videos choose what's offered; with neither set, both
	// are.
	Photos, Videos bool
}

// PickMedia lets the user pick photos and videos, several at once, and
// returns the original files - full size, in their own format (HEIC,
// MOV, ...), not converted - in the order picked. On iOS it's the Photos
// picker (PHPicker, iOS 14 and later), on Android the system Photo
// Picker (Android 13, or 11 and 12 with the updated media module): both
// need no permission, and they're where most of what a phone user sends
// lives. Elsewhere, and on Android without the Photo Picker, it's the
// file picker for images and videos. On iOS and desktops each
// file's Path is set (a temporary copy on iOS). It returns ErrCanceled
// when the user picks nothing.
//
//	picked, err := files.PickMedia(ctx, app, files.MediaOptions{})
func PickMedia(ctx context.Context, a *app.App, opts MediaOptions) ([]app.PickedFile, error) {
	if !opts.Photos && !opts.Videos {
		opts.Photos, opts.Videos = true, true
	}
	rcs, err := picker.PickMedia(ctx, apphost.Of(a), opts.Limit, opts.Photos, opts.Videos)
	if errors.Is(err, picker.ErrUseFallback) {
		return pickMediaFiles(ctx, a, opts)
	}
	if err != nil {
		return nil, err
	}
	files := make([]app.PickedFile, len(rcs))
	for i, f := range rcs {
		files[i] = describe(f)
	}
	return files, nil
}

// pickMediaFiles is PickMedia through the file picker.
func pickMediaFiles(ctx context.Context, a *app.App, opts MediaOptions) ([]app.PickedFile, error) {
	var types []string
	if opts.Photos {
		types = append(types, "image/*")
	}
	if opts.Videos {
		types = append(types, "video/*")
	}
	files, err := Pick(ctx, a, PickOptions{Types: types, Multiple: opts.Limit != 1})
	if err != nil {
		return nil, err
	}
	if opts.Limit > 0 && len(files) > opts.Limit {
		for _, f := range files[opts.Limit:] {
			f.Close()
		}
		files = files[:opts.Limit]
	}
	return files, nil
}
