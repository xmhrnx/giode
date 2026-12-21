//go:build !js || !wasm

package web

func available() bool { return false }
func browser(object, method string, args ...any) (string, bool, error) {
	return "", false, ErrUnavailable
}
func element(string, string) error                              { return ErrUnavailable }
func listen(string, func(Event)) (func(), error)                { return nil, ErrUnavailable }
func promise(string, string, func(string, error), ...any) error { return ErrUnavailable }
func download(string, string, []byte) error                     { return ErrUnavailable }

func prerenderData(any) error { return ErrUnavailable }
