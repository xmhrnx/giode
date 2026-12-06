// Package files opens and saves the user's files through the
// platform's dialogs and pickers: the native open and save dialogs on
// desktops, the system pickers on Android and iOS (the only way apps
// there can read the user's files), the folder picker, the photo and
// media pickers, and the Downloads folder.
//
// Every function blocks until the user decides, so call them from a
// goroutine, never from a click handler or anything else running on
// the UI goroutine - the dialogs need the event loop running:
//
//	go func() {
//		f, err := files.Open(ctx, app, files.Filter{Extensions: []string{"wav", "mp3"}})
//		if errors.Is(err, giode.ErrCanceled) {
//			return
//		}
//		...
//	}()
package files

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform/picker"
)

// ErrCanceled is returned when the user closes a dialog or picker
// without choosing: giode.ErrCanceled.
var ErrCanceled = app.ErrCanceled

// Filter limits the files Open and OpenMany offer.
type Filter struct {
	// Extensions lists the accepted file extensions, with or without
	// the leading dot: "wav", ".mp3". Empty accepts any file.
	Extensions []string
}

func extensions(filters []Filter) []string {
	var exts []string
	for _, f := range filters {
		for _, e := range f.Extensions {
			if e == "" {
				continue
			}
			if !strings.HasPrefix(e, ".") {
				e = "." + e
			}
			exts = append(exts, e)
		}
	}
	return exts
}

// Open shows the platform's file picker and returns the file the user
// chose, open for reading. On Android and iOS that's the system picker;
// on desktops it's the native open dialog (through the XDG desktop
// portal on Linux).
//
// It returns ErrCanceled when the user closes the picker, and
// ctx.Err() when ctx ends first (the picker may stay open; a file
// chosen after that is closed). One file dialog shows at a time;
// further calls wait for it. Pick also says what the file is.
func Open(ctx context.Context, a *app.App, filter ...Filter) (io.ReadCloser, error) {
	exts := extensions(filter)
	return apphost.Await(ctx, func() (io.ReadCloser, error) {
		fs, err := chooseFiles(apphost.Of(a), exts, false)
		if err != nil {
			return nil, err
		}
		return fs[0], nil
	}, closeFile[io.ReadCloser])
}

// OpenMany is Open for choosing several files at once.
func OpenMany(ctx context.Context, a *app.App, filter ...Filter) ([]io.ReadCloser, error) {
	exts := extensions(filter)
	return apphost.Await(ctx, func() ([]io.ReadCloser, error) {
		return chooseFiles(apphost.Of(a), exts, true)
	}, func(fs []io.ReadCloser) {
		for _, f := range fs {
			f.Close()
		}
	})
}

// Save shows the platform's save dialog, suggesting name, and returns
// the file the user chose, open for writing; close it when done. On
// Android that's the system's "create document" picker.
func Save(ctx context.Context, a *app.App, name string) (io.WriteCloser, error) {
	return apphost.Await(ctx, func() (io.WriteCloser, error) {
		return apphost.Of(a).Explorer().CreateFile(name)
	}, closeFile[io.WriteCloser])
}

func closeFile[T io.Closer](f T) { f.Close() }

// chooseFiles shows the platform's open dialog: its own where it has
// one, else Gio's explorer.
func chooseFiles(h apphost.Host, exts []string, multiple bool) ([]io.ReadCloser, error) {
	files, err := picker.OpenFiles(h, exts, multiple)
	if !errors.Is(err, picker.ErrUseFallback) {
		return files, err
	}
	if !multiple {
		f, err := h.Explorer().ChooseFile(exts...)
		if err != nil {
			return nil, err
		}
		return []io.ReadCloser{f}, nil
	}
	return h.Explorer().ChooseFiles(exts...)
}
