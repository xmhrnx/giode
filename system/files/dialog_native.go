//go:build !js

package files

import (
	"context"
	"errors"
	"io"

	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform/picker"
)

func createFile(_ context.Context, h apphost.Host, name string) (io.WriteCloser, error) {
	return h.Explorer().CreateFile(name)
}

func chooseFolder(_ context.Context, h apphost.Host, opts FolderOptions) (string, error) {
	return picker.PickFolder(h, opts.Title, opts.Directory)
}

// chooseFiles shows the platform's open dialog: its own where it has
// one, else Gio's explorer.
func chooseFiles(_ context.Context, h apphost.Host, exts []string, multiple bool) ([]io.ReadCloser, error) {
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
