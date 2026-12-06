// Package elevate runs the app with administrator rights, for work
// that needs them: raw disk access, system settings.
package elevate

import (
	"os"
	"strconv"

	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/internal/platform/elevate"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/app/host"
	"github.com/xmhrnx/giode/v2/internal/apphost"
)

// ErrDeclined is returned by Restart when the user refuses the
// administrator prompt.
var ErrDeclined = platform.ErrDeclined

// IsElevated reports whether the app runs with administrator rights:
// elevated by UAC on Windows, as root on Linux and macOS.
func IsElevated() bool { return elevate.IsElevated() }

// Restart starts a new copy of the app with administrator
// rights and quits this one, for work that needs them (raw disk
// access, system settings). The system asks the user first: UAC on
// Windows, pkexec (polkit) on Linux, an administrator password prompt
// on macOS. args are the new copy's arguments, os.Args[1:] when nil.
//
// It returns once the new copy is starting, or ErrDeclined when the
// user refuses, leaving this copy running. With a SingleInstanceLock
// the new copy waits for this one to quit and takes the lock over.
// It returns giode.ErrNotSupported on Android, iOS and the web.
//
// Running a whole GUI as root is what some disk tools need, but it's a
// big hammer: prefer a small elevated helper when the work allows.
func Restart(a *app.App, args ...string) error {
	if args == nil {
		args = os.Args[1:]
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args = append([]string{host.WaitArg + strconv.Itoa(os.Getpid())}, args...)
	if err := elevate.Start(apphost.Of(a), exe, args); err != nil {
		return err
	}
	a.Quit()
	return nil
}
