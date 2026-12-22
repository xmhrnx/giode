package signin

import (
	"context"
	"errors"

	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/internal/webauthn"
	"github.com/xmhrnx/giode/v2/services/auth"
)

func PasskeyCreate(ctx context.Context, _ platform.Host, _ webauthn.Creation, raw []byte) ([]byte, error) {
	return credential(ctx, "create", raw)
}

func PasskeyGet(ctx context.Context, _ platform.Host, _ webauthn.Request, raw []byte) ([]byte, error) {
	return credential(ctx, "get", raw)
}

func credential(ctx context.Context, op string, raw []byte) ([]byte, error) {
	v, err := browser.Await(ctx, "passkey", op, string(raw))
	if errors.Is(err, platform.ErrCanceled) || errors.Is(err, platform.ErrDeclined) {
		return nil, auth.ErrCanceled
	}
	if errors.Is(err, platform.ErrNotSupported) {
		return nil, auth.ErrUnsupported
	}
	if err != nil {
		return nil, err
	}
	return []byte(v.String()), nil
}
