package screencap

import (
	"context"
	"errors"
	"syscall/js"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

// Browsers show their own source picker. They do not expose a list of
// desktops, tabs or windows to the page before consent.
func sources(ctx context.Context) ([]Source, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	nav := js.Global().Get("navigator")
	if !nav.Truthy() || !browser.Has(nav.Get("mediaDevices"), "getDisplayMedia") {
		return nil, giode.ErrNotSupported
	}
	return nil, nil
}

type platformCapture struct{ capture *browser.Capture }

func (p platformCapture) stop() {
	if p.capture != nil {
		p.capture.Close()
	}
}

func (c *Capture) start(ctx context.Context, _ *giode.App) error {
	if c.opts.Source != "" {
		return giode.ErrNotSupported
	}
	v, err := browser.Start(ctx, true, map[string]any{"frameRate": c.opts.FPS}, c.opts.FPS, c.opts.MaxSize, c.deliver, c.Stop)
	if errors.Is(err, platform.ErrDeclined) {
		return ErrPermissionDenied
	}
	c.plat.capture = v
	return err
}
