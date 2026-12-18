//go:build (!windows && !darwin && !linux && !js) || (!cgo && (darwin || linux)) || (linux && nox11 && !android)

package native

import "github.com/xmhrnx/giode/v2/internal/platform"

func openDriver(platform.Host, string, uint64) (driver, error) { return nil, platform.ErrNotSupported }
