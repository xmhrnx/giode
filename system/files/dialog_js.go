package files

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/browser"
)

func chooseFiles(ctx context.Context, _ apphost.Host, exts []string, multiple bool) ([]io.ReadCloser, error) {
	paths, err := browser.Await(ctx, "pick", strings.Join(exts, ","), multiple, false)
	if err != nil {
		return nil, err
	}
	var files []io.ReadCloser
	for i := 0; i < paths.Length(); i++ {
		f, err := os.Open(paths.Index(i).String())
		if err != nil {
			for _, file := range files {
				file.Close()
			}
			return nil, err
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		return nil, ErrCanceled
	}
	return files, nil
}

func chooseFolder(ctx context.Context, _ apphost.Host, opts FolderOptions) (string, error) {
	root, err := browser.Await(ctx, "pick", "", true, true)
	if err != nil {
		return "", err
	}
	return root.String(), nil
}

func createFile(ctx context.Context, _ apphost.Host, name string) (io.WriteCloser, error) {
	writer, err := browser.Await(ctx, "save", filepath.Base(name))
	if err != nil {
		return nil, err
	}
	return &browserWriter{writer}, nil
}

type browserWriter struct{ writer js.Value }

func (w *browserWriter) Write(p []byte) (int, error) {
	if !w.writer.Truthy() {
		return 0, os.ErrClosed
	}
	if _, err := browser.Await(context.Background(), "write", w.writer, browser.Bytes(p)); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (w *browserWriter) Close() error {
	if !w.writer.Truthy() {
		return os.ErrClosed
	}
	writer := w.writer
	w.writer = js.Undefined()
	_, err := browser.Await(context.Background(), "finish", writer)
	return err
}
