// Package browser bridges Go platform drivers to the browser event loop.
package browser

import (
	"context"
	"errors"
	"fmt"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func Has(object js.Value, method string) bool {
	return object.Truthy() && object.Get(method).Type() == js.TypeFunction
}

func Bytes(b []byte) js.Value {
	dst := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(dst, b)
	return dst
}

func Copy(src js.Value) []byte {
	b := make([]byte, src.Length())
	js.CopyBytesToGo(b, src)
	return b
}

func failure(name, message string) error {
	switch name {
	case "AbortError":
		return platform.ErrCanceled
	case "NotAllowedError", "SecurityError":
		return fmt.Errorf("%w: %s", platform.ErrDeclined, message)
	case "NotSupportedError":
		return platform.ErrNotSupported
	case "NotFoundError":
		return platform.ErrNotFound
	}
	return fmt.Errorf("browser: %s: %s", name, message)
}

// Call invokes a synchronous browser operation and preserves DOM exceptions.
func Call(method string, args ...any) (v js.Value, err error) {
	api := js.Global().Get("giodeBrowser")
	if !Has(api, method) {
		return js.Undefined(), platform.ErrNotSupported
	}
	defer func() {
		if p := recover(); p != nil {
			if e, ok := p.(js.Error); ok {
				err = failure(e.Get("name").String(), e.Get("message").String())
				return
			}
			panic(p)
		}
	}()
	return api.Call(method, args...), nil
}

// Await starts the operation immediately, while the triggering gesture is
// active. Cancellation disconnects the JS callback before releasing it, even
// for a permission prompt which may never settle.
func Await(ctx context.Context, method string, args ...any) (js.Value, error) {
	if err := ctx.Err(); err != nil {
		return js.Undefined(), err
	}
	type result struct {
		v   js.Value
		err error
	}
	done := make(chan result, 1)
	cb := js.FuncOf(func(_ js.Value, a []js.Value) any {
		var err error
		if len(a) > 1 {
			err = failure(a[1].String(), a[2].String())
		}
		done <- result{a[0], err}
		return nil
	})
	defer cb.Release()
	op, err := Call("request", method, args, cb)
	if err != nil {
		return js.Undefined(), err
	}
	select {
	case r := <-done:
		return r.v, r.err
	case <-ctx.Done():
		// If the result has already been handed off, its resources belong to Go.
		if !op.Invoke().Bool() {
			r := <-done
			return r.v, r.err
		}
		return js.Undefined(), ctx.Err()
	}
}

func Permission(ctx context.Context, kind string) (bool, error) {
	_, err := Await(ctx, "permission", kind)
	if errors.Is(err, platform.ErrDeclined) {
		return false, nil
	}
	return err == nil, err
}
