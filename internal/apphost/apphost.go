// Package apphost gives Giode's packages outside package app what they
// need of an *app.App that it doesn't export: its platform host and its
// file dialogs. Package app registers itself in init, so every package
// handed an *app.App can reach them.
package apphost

import (
	"context"
	"errors"
	"path/filepath"

	"gioui.org/x/explorer"

	"github.com/xmhrnx/giode/v2/app/host"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

// Host is an App as the platform packages see it.
type Host interface {
	platform.Host
	// Explorer shows the file dialogs Gio has; it sees every window
	// event.
	Explorer() *explorer.Explorer
}

var (
	of      func(a any) Host
	current func() (Host, bool)
)

// Register is called by package app with the functions that turn an
// *app.App into a Host and return the most recently created one.
func Register(get func(a any) Host, latest func() (Host, bool)) {
	of, current = get, latest
}

// Of returns a's Host; a is an *app.App.
func Of(a any) Host { return of(a) }

// Current returns the most recently created App's Host, if there is
// one.
func Current() (Host, bool) {
	if current == nil {
		return nil, false
	}
	return current()
}

// Await runs f on its own goroutine and returns its result, or
// ctx.Err() if ctx ends first, in which case a result arriving later is
// passed to discard (when f succeeded). Gio explorer errors map to
// giode's: ErrCanceled and ErrNotSupported.
func Await[T any](ctx context.Context, f func() (T, error), discard func(T)) (T, error) {
	type result struct {
		v   T
		err error
	}
	done := make(chan result, 1)
	go func() {
		v, err := f()
		done <- result{v, err}
	}()
	select {
	case r := <-done:
		switch {
		case errors.Is(r.err, explorer.ErrUserDecline):
			r.err = platform.ErrCanceled
		case errors.Is(r.err, explorer.ErrNotAvailable):
			r.err = host.ErrNotSupported
		}
		return r.v, r.err
	case <-ctx.Done():
		go func() {
			if r := <-done; r.err == nil {
				discard(r.v)
			}
		}()
		var zero T
		return zero, ctx.Err()
	}
}

// MIMEType is the type of the file at path, from its extension, or
// application/octet-stream.
func MIMEType(path string) string {
	if t := platform.MIMEType(filepath.Ext(path)); t != "" {
		return t
	}
	return "application/octet-stream"
}

// FolderName is folder, else the app's name (AppName, then its title),
// as a file name.
func FolderName(h Host, appName, folder string) string {
	if folder == "" {
		folder = appName
		if folder == "" {
			folder = h.Title()
		}
	}
	return platform.SanitizeFileName(folder)
}
