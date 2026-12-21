package audio

import (
	"context"
	"encoding/binary"
	"errors"
	"syscall/js"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

func devices(ctx context.Context, input bool) ([]Device, error) {
	kind := "audiooutput"
	if input {
		kind = "audioinput"
	}
	v, err := browser.Await(ctx, "devices", kind)
	if err != nil {
		return nil, err
	}
	out := make([]Device, v.Length())
	for i := range out {
		d := v.Index(i)
		id := d.Get("deviceId").String()
		out[i] = Device{ID: id, Name: d.Get("label").String(), Default: id == "default" || i == 0}
	}
	return out, nil
}

func requestPermission(ctx context.Context, _ *giode.App) (bool, error) {
	return browser.Permission(ctx, "audio")
}

type stream struct {
	handle   js.Value
	callback js.Func
}

type platformInput = stream
type platformOutput = stream

func (s *stream) start(ctx context.Context, opts Options, input bool, transfer func([]int16)) error {
	params := map[string]any{"rate": opts.SampleRate, "channels": opts.Channels, "device": opts.Device, "voice": opts.Voice, "input": input}
	var bytes []byte
	var samples []int16
	s.callback = js.FuncOf(func(_ js.Value, args []js.Value) any {
		b := args[0]
		if len(bytes) != b.Length() {
			bytes = make([]byte, b.Length())
			samples = make([]int16, len(bytes)/2)
		}
		if input {
			js.CopyBytesToGo(bytes, b)
			for i := range samples {
				samples[i] = int16(binary.LittleEndian.Uint16(bytes[2*i:]))
			}
			transfer(samples)
		} else {
			transfer(samples)
			for i, sample := range samples {
				binary.LittleEndian.PutUint16(bytes[2*i:], uint16(sample))
			}
			js.CopyBytesToJS(b, bytes)
		}
		return nil
	})
	v, err := browser.Await(ctx, "audio", params, s.callback)
	if err != nil {
		s.callback.Release()
		if errors.Is(err, platform.ErrDeclined) {
			return ErrPermissionDenied
		}
		return err
	}
	s.handle = v
	return nil
}

func (s *stream) close() error { s.handle.Call("close"); s.callback.Release(); return nil }
func (in *Input) open(ctx context.Context, _ *giode.App) error {
	return in.plat.start(ctx, in.opts, true, in.deliver)
}

func (o *Output) open(ctx context.Context, _ *giode.App) error {
	return o.plat.start(ctx, o.opts, false, o.pull)
}
