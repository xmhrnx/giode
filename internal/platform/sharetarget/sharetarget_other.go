//go:build !android && !ios && !js

package sharetarget

import "github.com/xmhrnx/giode/v2/internal/mobile"

// Desktops aren't share targets.
func Listen(deliver func(mobile.Shared)) error { return nil }

// IsShareScheme is for iOS's share extension.
func IsShareScheme(scheme string) bool { return false }
