//go:build js && wasm

package web

import (
	"errors"
	"fmt"
	"sync"
	"syscall/js"
)

func recoverBrowser(err *error) {
	if value := recover(); value != nil {
		*err = fmt.Errorf("web: %v", value)
	}
}

func element(id, method string) (err error) {
	if !available() {
		return ErrUnavailable
	}
	defer recoverBrowser(&err)
	el := Document().Call("getElementById", id)
	if !el.Truthy() {
		return fmt.Errorf("web: missing element %q", id)
	}
	el.Call(method)
	return nil
}
func listen(name string, fn func(Event)) (cancel func(), err error) {
	if !available() {
		return nil, ErrUnavailable
	}
	defer recoverBrowser(&err)
	target := Window()
	switch name {
	case "visibilitychange", "fullscreenchange", "selectionchange", "pointerlockchange", "DOMContentLoaded":
		target = Document()
	}
	handler := js.FuncOf(func(this js.Value, args []js.Value) any {
		e := args[0]
		str := func(o js.Value, key string) string {
			if v := o.Get(key); v.Type() == js.TypeString {
				return v.String()
			}
			return ""
		}
		number := func(key string) float64 {
			if v := e.Get(key); v.Type() == js.TypeNumber {
				return v.Float()
			}
			return 0
		}
		t := e.Get("target")
		fn(Event{Type: name, Key: str(e, "key"), TargetID: str(t, "id"), Value: str(t, "value"), Checked: t.Get("checked").Truthy(), X: number("clientX"), Y: number("clientY"), Ctrl: e.Get("ctrlKey").Truthy(), Alt: e.Get("altKey").Truthy(), Shift: e.Get("shiftKey").Truthy(), Meta: e.Get("metaKey").Truthy()})
		return nil
	})
	defer func() {
		if cancel == nil {
			handler.Release()
		}
	}()
	target.Call("addEventListener", name, handler)
	return sync.OnceFunc(func() { target.Call("removeEventListener", name, handler); handler.Release() }), nil
}
func promise(object, method string, done func(string, error), args ...any) (err error) {
	if !available() {
		return ErrUnavailable
	}
	defer recoverBrowser(&err)
	var target js.Value
	switch object {
	case "clipboard":
		target = Window().Get("navigator").Get("clipboard")
	case "element":
		target = Document().Call("getElementById", args[0])
		args = args[1:]
	default:
		target = Window().Get(object)
	}
	if !target.Truthy() || target.Get(method).Type() != js.TypeFunction {
		return fmt.Errorf("web: %s: %w", method, ErrUnavailable)
	}
	result := target.Call(method, args...)
	var success, failure js.Func
	release := func() { success.Release(); failure.Release() }
	success = js.FuncOf(func(_ js.Value, values []js.Value) any {
		defer release()
		s := ""
		if len(values) > 0 && values[0].Type() == js.TypeString {
			s = values[0].String()
		}
		done(s, nil)
		return nil
	})
	failure = js.FuncOf(func(_ js.Value, values []js.Value) any {
		defer release()
		msg := "request failed"
		if len(values) > 0 {
			msg = Window().Get("String").Invoke(values[0]).String()
		}
		done("", errors.New(msg))
		return nil
	})
	attached := false
	defer func() {
		if !attached {
			release()
		}
	}()
	result.Call("then", success, failure)
	attached = true
	return nil
}
func download(name, media string, data []byte) (err error) {
	if !available() {
		return ErrUnavailable
	}
	defer recoverBrowser(&err)
	buf := Window().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(buf, data)
	blob := Window().Get("Blob").New([]any{buf}, map[string]any{"type": media})
	urls := Window().Get("URL")
	href := urls.Call("createObjectURL", blob)
	defer func() {
		var cleanup js.Func
		cleanup = js.FuncOf(func(js.Value, []js.Value) any {
			defer cleanup.Release()
			urls.Call("revokeObjectURL", href)
			return nil
		})
		Window().Call("setTimeout", cleanup, 1000)
	}()
	a := Document().Call("createElement", "a")
	a.Set("href", href)
	a.Set("download", name)
	Document().Get("body").Call("appendChild", a)
	defer a.Call("remove")
	a.Call("click")
	return nil
}
