//go:build !js || !wasm

package web

func available() bool { return false }
func browser(object, method string, args ...any) (string, bool, error) {
	return "", false, ErrUnavailable
}
