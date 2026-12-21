// Package shortcut registers system-wide desktop key combinations.
package shortcut

import (
	"context"
	"errors"
	"strings"
)

func Register(ctx context.Context, chord string, fn func()) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	parts := strings.Split(strings.ToLower(chord), "+")
	if len(parts) < 2 || fn == nil {
		return nil, errors.New("shortcut: expected modifier+key and callback")
	}
	return register(ctx, parts, fn)
}
