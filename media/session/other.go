//go:build !js && (!linux || android)

package session

import "github.com/xmhrnx/giode/v2/internal/platform"

func Open(Metadata, func(Action)) (Session, error) { return nil, platform.ErrNotSupported }
