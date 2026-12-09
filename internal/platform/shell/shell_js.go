package shell

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

// OpenURL opens u in a new tab.
func OpenURL(ctx context.Context, h platform.Host, u string) error {
	js.Global().Call("open", u, "_blank", "noopener")
	return nil
}

func OpenWith(ctx context.Context, h platform.Host, path, mime string) error {
	return platform.ErrNotSupported
}

func OpenFolder(ctx context.Context, h platform.Host, path string) error {
	return platform.ErrNotSupported
}

func SaveToDownloads(ctx context.Context, path, mime, folder string) (string, error) {
	return "", platform.ErrNotSupported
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

func ShareText(ctx context.Context, h platform.Host, text, subject, title string) (err error) {
	if err = ctx.Err(); err != nil {
		return err
	}
	data := shareData(text, subject, title)
	if !browserCanShare(data) {
		return platform.ErrNotSupported
	}
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(js.Error); ok {
				err = e
				return
			}
			panic(r)
		}
	}()
	p := js.Global().Get("navigator").Call("share", data)
	result := make(chan error, 1)
	var yes, no js.Func
	finish := func(err error) { result <- err; yes.Release(); no.Release() }
	yes = js.FuncOf(func(js.Value, []js.Value) any { finish(nil); return nil })
	no = js.FuncOf(func(_ js.Value, args []js.Value) any {
		var cause error = errors.New("browser refused the share request")
		if len(args) > 0 && args[0].Type() == js.TypeObject {
			if args[0].Get("name").String() == "AbortError" {
				cause = context.Canceled
			} else {
				cause = fmt.Errorf("web share: %s", args[0].Get("message").String())
			}
		}
		finish(cause)
		return nil
	})
	p.Call("then", yes, no)
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func ShareFiles(ctx context.Context, h platform.Host, files []File, mime, title string) error {
	return platform.ErrNotSupported
}
