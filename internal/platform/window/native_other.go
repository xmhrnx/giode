//go:build !windows && !(darwin && !ios) && !(linux && !android)

package window

import "github.com/xmhrnx/giode/v2/internal/platform"

// Phones and the web have one window, which apps don't hide.

func Init(transparent bool)      {}
func MenuBarApp()                {}
func Hide(h platform.Host) bool  { return false }
func Show(h platform.Host)       {}
func Raise(h platform.Host) bool { return false }
func Shown(h platform.Host)      {}
