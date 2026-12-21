//go:build !windows && !darwin && !android && !js

package signin

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/internal/webauthn"
	"github.com/xmhrnx/giode/v2/services/auth"
)

func PasskeyCreate(context.Context, platform.Host, webauthn.Creation, []byte) ([]byte, error) {
	return nil, auth.ErrUnsupported
}

func PasskeyGet(context.Context, platform.Host, webauthn.Request, []byte) ([]byte, error) {
	return nil, auth.ErrUnsupported
}
