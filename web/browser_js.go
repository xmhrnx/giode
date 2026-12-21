//go:build js && wasm

package web

import (
	"encoding/json"
	"fmt"
	"syscall/js"
)

// Window and Document expose the complete browser API for advanced use.
func Window() js.Value   { return js.Global().Get("window") }
func Document() js.Value { return js.Global().Get("document") }
func available() bool    { return Window().Truthy() && Document().Truthy() }

func browser(object, method string, args ...any) (text string, found bool, err error) {
	if !available() {
		return "", false, ErrUnavailable
	}
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("web: %s.%s: %v", object, method, p)
		}
	}()
	obj := Window().Get(object)
	if !obj.Truthy() {
		return "", false, ErrUnavailable
	}
	var value js.Value
	switch method {
	case "":
		value = obj.Get(args[0].(string))
	case "matchMedia":
		value = obj.Call(method, args...).Get("matches")
	case "=":
		obj.Set(args[0].(string), args[1])
		return "", false, nil
	default:
		value = obj.Call(method, args...)
	}
	if value.IsNull() || value.IsUndefined() {
		return "", false, nil
	}
	return js.Global().Get("String").Invoke(value).String(), true, nil
}

func prerenderData(dst any) error {
	if js.Global().Get("giodePublish").Type() != js.TypeFunction {
		return ErrUnavailable
	}
	data := js.Global().Get("giodePrerenderData")
	if data.Type() != js.TypeString {
		return ErrUnavailable
	}
	return json.Unmarshal([]byte(data.String()), dst)
}
