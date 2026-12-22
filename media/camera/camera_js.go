package camera

import (
	"context"
	"errors"
	"image"
	"syscall/js"

	"gioui.org/f32"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

var supported = js.Global().Get("navigator").Truthy() && browser.Has(js.Global().Get("navigator").Get("mediaDevices"), "getUserMedia")

func devices(ctx context.Context) ([]Device, error) {
	v, err := browser.Await(ctx, "devices", "videoinput")
	if err != nil {
		return nil, err
	}
	out := make([]Device, v.Length())
	for i := range out {
		d := v.Index(i)
		out[i] = Device{ID: d.Get("deviceId").String(), Name: d.Get("label").String()}
	}
	return out, nil
}

func requestPermission(ctx context.Context, _ *giode.App) (bool, error) {
	return browser.Permission(ctx, "video")
}

type platformCamera struct {
	stream *browser.Capture
	raw    chan rawFrame
}

func (c *Camera) open(ctx context.Context) error {
	facing := "environment"
	if c.opts.Facing == Front {
		facing = "user"
	}
	opts := map[string]any{"facingMode": facing}
	if c.opts.Device != "" {
		opts = map[string]any{"deviceId": map[string]any{"exact": c.opts.Device}}
	}
	v, err := browser.Start(ctx, false, opts, 30, 0, func(img *image.RGBA) {
		c.deliver(rawFrame{rgba: img, w: img.Rect.Dx(), h: img.Rect.Dy()})
	}, func() { c.Close(); c.reportError(ErrClosed) })
	if errors.Is(err, platform.ErrDeclined) {
		return ErrPermissionDenied
	}
	if err == nil {
		c.plat = platformCamera{stream: v, raw: c.raw}
	}
	return err
}

func (p platformCamera) close() { p.stream.Close(); close(p.raw) }
func (p platformCamera) capture(ctx context.Context) ([]byte, error) {
	b, err := browser.Await(ctx, "photo", p.stream.Value)
	if err != nil {
		return nil, err
	}
	return browser.Copy(b), nil
}

func (p platformCamera) hasTorch() bool { return p.stream.Value.Get("torch").Bool() }
func (p platformCamera) setTorch(on bool) error {
	_, err := browser.Await(context.Background(), "constraints", p.stream.Value, map[string]any{"torch": on})
	return err
}

func (p platformCamera) focus(pt f32.Point) error {
	_, err := browser.Await(context.Background(), "constraints", p.stream.Value, map[string]any{"pointsOfInterest": []any{map[string]any{"x": pt.X, "y": pt.Y}}})
	return err
}
