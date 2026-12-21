//go:build !android && !darwin && !linux && !windows && !js

package push

import (
	"context"

	"github.com/xmhrnx/giode/v2"
)

func start(a *giode.App) error { return giode.ErrNotSupported }

func token(ctx context.Context) (string, error) { return "", giode.ErrNotSupported }

func requestPermission(ctx context.Context, a *giode.App) (bool, error) { return true, nil }

func unregister() error          { return giode.ErrNotSupported }
func keys() (WebPushKeys, error) { return WebPushKeys{}, giode.ErrNotSupported }
