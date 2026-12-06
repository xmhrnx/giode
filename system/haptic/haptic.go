// Package haptic plays haptic feedback on the device: through the
// view's haptic feedback on Android (which follows the user's touch
// feedback setting) and the feedback generators on iOS. It does nothing
// on platforms without haptics.
package haptic

import (
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform/keepawake"
)

// Kind is a kind of haptic feedback.
type Kind int

const (
	// Light is a light tap, for selections and key presses.
	Light Kind = iota
	// Medium is a firmer tap, for confirming a control.
	Medium
	// Heavy is the long-press feedback.
	Heavy
	// Success confirms a completed action (send, approve).
	Success
	// Warning flags a rejected or risky action.
	Warning
)

// Play plays k through the app's window. It returns at once, and does
// nothing before the app has a window.
func Play(k Kind) {
	if h, ok := apphost.Current(); ok {
		go keepawake.Haptic(h, int(k))
	}
}
