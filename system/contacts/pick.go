//go:build !js

package contacts

import (
	"context"

	"github.com/xmhrnx/giode/v2/app"
)

func Pick(ctx context.Context, a *app.App) ([]Contact, error) { return pickFile(ctx, a) }
