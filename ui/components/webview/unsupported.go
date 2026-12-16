//go:build (!windows && !darwin && !linux && !js) || (!cgo && (darwin || linux)) || (linux && nox11 && !android) || (windows && !amd64 && !arm64)

package webview

import "github.com/xmhrnx/giode/v2/internal/platform"

func newDriver(platform.Host, func(event)) (driver, error) {
	return nil, platform.ErrNotSupported
}
