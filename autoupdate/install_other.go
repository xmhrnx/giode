//go:build ios || (!linux && !darwin && !windows && !android)

package autoupdate

import (
	"context"
	"errors"
)

func managed(string) bool                                            { return true }
func format(string, Config) string                                   { return "" }
func install(context.Context, Config, release, string, string) error { return errors.ErrUnsupported }
