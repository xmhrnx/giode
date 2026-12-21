//go:build !js || !wasm

package webdom

import "errors"

func Run(title string, view func() any) error { return errors.New("web.Run requires giode build web") }

func Invalidate() {}
