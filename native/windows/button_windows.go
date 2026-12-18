package windows

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/xmhrnx/giode/v2/native"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	getClass = user32.NewProc("GetClassNameW")
	send     = user32.NewProc("SendMessageW")
)

// Button is a borrowed Win32 button. It expires when WithButton returns.
type Button struct{ hwnd *uintptr }

// WithButton checks the class and runs f on the owning Win32 thread.
func WithButton(view native.View, f func(Button)) error {
	var wrong bool
	err := view.WithHandle(func(hwnd uintptr) {
		var name [32]uint16
		getClass.Call(hwnd, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
		class := windows.UTF16ToString(name[:])
		if class != "Button" && class != "BUTTON" {
			wrong = true
			return
		}
		defer func() { hwnd = 0 }()
		f(Button{hwnd: &hwnd})
	})
	if wrong {
		return errors.New("native/windows: expected a button")
	}
	return err
}

// SetShield shows or hides the system elevation shield.
func (b Button) SetShield(show bool) {
	if b.hwnd == nil || *b.hwnd == 0 {
		return
	}
	var value uintptr
	if show {
		value = 1
	}
	send.Call(*b.hwnd, 0x160c, 0, value) // BCM_SETSHIELD
}
