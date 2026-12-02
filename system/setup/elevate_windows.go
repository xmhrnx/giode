package setup

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procShellExecuteExW = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
	procMessageBoxW     = windows.NewLazySystemDLL("user32.dll").NewProc("MessageBoxW")
)

// shellExecuteInfo is SHELLEXECUTEINFOW.
type shellExecuteInfo struct {
	size      uint32
	mask      uint32
	hwnd      uintptr
	verb      *uint16
	file      *uint16
	params    *uint16
	dir       *uint16
	show      int32
	instApp   uintptr
	idList    uintptr
	class     *uint16
	keyClass  uintptr
	hotKey    uint32
	iconOrMon uintptr
	process   windows.Handle
}

// runElevated runs exe with args, asking for administrator rights first
// when elevated (UAC), and waits for it; its exit code is an error.
func runElevated(exe string, args []string, elevated bool) error {
	if !elevated {
		return runPlain(exe, args)
	}
	// NSIS takes /D= unquoted and last; the others need no quoting.
	params := strings.Join(args, " ")
	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString(exe)
	p, _ := syscall.UTF16PtrFromString(params)
	info := shellExecuteInfo{mask: 0x40 /* SEE_MASK_NOCLOSEPROCESS */, verb: verb, file: file, params: p, show: 0}
	info.size = uint32(unsafe.Sizeof(info))
	if r, _, err := procShellExecuteExW.Call(uintptr(unsafe.Pointer(&info))); r == 0 {
		if err == windows.ERROR_CANCELLED {
			return ErrDeclined
		}
		return fmt.Errorf("setup: %w", err)
	}
	defer windows.CloseHandle(info.process)
	windows.WaitForSingleObject(info.process, windows.INFINITE)
	var code uint32
	windows.GetExitCodeProcess(info.process, &code)
	if code != 0 {
		return fmt.Errorf("setup: the installation failed (exit code %d)", code)
	}
	return nil
}

// fail shows err in a message box.
func fail(err error) {
	text, _ := syscall.UTF16PtrFromString(err.Error())
	title, _ := syscall.UTF16PtrFromString("Setup")
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10 /* MB_ICONERROR */)
	windows.Exit(1)
}

// runPlain runs exe with args and waits; its exit code is an error.
// The command line is passed as is: NSIS takes /D= unquoted, spaces
// and all.
func runPlain(exe string, args []string) error {
	cmd := exec.Command(exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: syscall.EscapeArg(exe) + " " + strings.Join(args, " ")}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("setup: the installation failed: %w", err)
	}
	return nil
}
