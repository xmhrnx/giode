//go:build linux && !android && !giode_gio8

package window

import "github.com/xmhrnx/giode/v2/internal/platform"

func Init(transparent bool) {}

func waylandSetHidden(h platform.Host, hide bool) bool { return false }
func waylandActivate(h platform.Host) bool             { return false }
