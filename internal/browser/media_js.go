package browser

import (
	"context"
	"image"
	"syscall/js"
)

// FrameCallback synchronously copies browser pixels before returning the
// canvas to the browser. Consumers can retain the resulting Go image.
func FrameCallback(send func(*image.RGBA)) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) any {
		img := image.NewRGBA(image.Rect(0, 0, args[1].Int(), args[2].Int()))
		js.CopyBytesToGo(img.Pix, args[0])
		send(img)
		return nil
	})
}

type Capture struct {
	Value      js.Value
	frame, end js.Func
}

func Start(ctx context.Context, display bool, opts map[string]any, fps, maxSize int, send func(*image.RGBA), end func()) (*Capture, error) {
	c := &Capture{frame: FrameCallback(send), end: js.FuncOf(func(js.Value, []js.Value) any { go end(); return nil })}
	v, err := Await(ctx, "capture", display, opts, fps, maxSize, c.frame, c.end)
	if err != nil {
		c.frame.Release()
		c.end.Release()
		return nil, err
	}
	c.Value = v
	return c, nil
}

func (c *Capture) Close() { c.Value.Call("close"); c.frame.Release(); c.end.Release() }
