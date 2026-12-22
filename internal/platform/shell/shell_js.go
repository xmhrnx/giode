package shell

import (
	"context"
	"net/url"
	"os"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

// OpenURL opens u in a new tab.
func OpenURL(ctx context.Context, h platform.Host, u string) error {
	js.Global().Call("open", u, "_blank", "noopener")
	return nil
}

func OpenWith(ctx context.Context, h platform.Host, path, mime string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := browser.Call("openFile", path, mime)
	return err
}

func OpenFolder(ctx context.Context, h platform.Host, path string) error {
	return platform.ErrNotSupported
}

func SaveToDownloads(ctx context.Context, path, mime, folder string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	v, err := browser.Call("download", path, mime)
	if err != nil {
		return "", err
	}
	return v.String(), nil
}

func OpenDownloads(ctx context.Context, h platform.Host, folder string) error {
	return platform.ErrNotSupported
}

func shareData(text, subject, title string) map[string]any {
	data := map[string]any{"text": text}
	if u, err := url.ParseRequestURI(text); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		data = map[string]any{"url": text}
	}
	if title == "" {
		title = subject
	}
	if title != "" {
		data["title"] = title
	}
	return data
}

func browserCanShare(data map[string]any) bool {
	nav := js.Global().Get("navigator")
	return nav.Truthy() && nav.Get("share").Type() == js.TypeFunction && (nav.Get("canShare").Type() != js.TypeFunction || nav.Call("canShare", data).Bool())
}

func CanShareText(text, subject, title string) bool {
	return browserCanShare(shareData(text, subject, title))
}

func ShareText(ctx context.Context, h platform.Host, text, subject, title string) error {
	_, err := browser.Await(ctx, "share", shareData(text, subject, title))
	return err
}

func ShareFiles(ctx context.Context, h platform.Host, files []File, mime, title string) error {
	items := make([]any, 0, len(files))
	for _, f := range files {
		if _, err := os.Stat(f.Path); err != nil {
			return err
		}
		file, err := browser.Call("file", f.Path, f.MIME)
		if err != nil {
			return err
		}
		items = append(items, file)
	}
	_, err := browser.Await(ctx, "share", map[string]any{"files": items, "title": title})
	return err
}
