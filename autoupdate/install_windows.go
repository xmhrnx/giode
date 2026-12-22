package autoupdate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func managed(target string) bool {
	if target == "" || strings.Contains(strings.ToLower(target), `\windowsapps\`) {
		return true
	}
	api := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetCurrentPackageFullName")
	if api.Find() != nil {
		return true
	}
	var size uint32
	code, _, _ := api.Call(uintptr(unsafe.Pointer(&size)), 0)
	return code != uintptr(windows.APPMODEL_ERROR_NO_PACKAGE)
}

func format(target string, c Config) string {
	if c.Repo == "sonora" || c.Repo == "GoDownload" {
		return "zip"
	}
	if c.Repo == "gocode" {
		return "exe"
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(target), "Uninstall.exe")); err != nil {
		switch c.Repo {
		case "anyfile", "goplay":
			return "zip"
		case "coffer", "DesignTool":
			return "setup"
		default:
			return "exe"
		}
	}
	return "setup"
}

// Wait for normal shutdown so an installer cannot close a busy application.
// Pass paths as environment data, never as PowerShell source.
func afterExit(script string, env ...string) error {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	wait := "Wait-Process -Id " + strconv.Itoa(os.Getpid()) + " -ErrorAction SilentlyContinue; "
	cmd := exec.Command(filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", wait+script)
	cmd.Env = append(os.Environ(), env...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err = cmd.Start(); err != nil {
		return err
	}
	// Once started the helper owns the installer until it finishes.
	_ = cmd.Process.Release()
	return nil
}

func removeAfterExit(path string) {
	_ = afterExit("Remove-Item -LiteralPath $env:UPDATE_OLD", "UPDATE_OLD="+path)
}

func install(ctx context.Context, c Config, r release, target, path string) error {
	if c.Repo == "giode" || format(target, c) != "setup" {
		return portable(c, target, path)
	}
	dir, err := os.MkdirTemp("", "pending-update-*")
	if err != nil {
		return err
	}
	setup := filepath.Join(dir, "setup.exe")
	if err = os.Rename(path, setup); err != nil {
		os.Remove(dir)
		return err
	}
	arg := "/S"
	if c.Repo == "goplay" {
		arg = "--install"
	}
	a := pick(c, r, "setup", runtime.GOARCH)
	err = afterExit(`$p=$env:UPDATE_SETUP; try {
 if ((Get-FileHash -LiteralPath $p -Algorithm SHA256).Hash -eq $env:UPDATE_SHA) {
 Start-Process -FilePath $p -ArgumentList $env:UPDATE_ARG -Wait
 }
 } finally { Remove-Item -LiteralPath $p; Remove-Item -LiteralPath (Split-Path $p) }`,
		"UPDATE_SETUP="+setup, "UPDATE_ARG="+arg, "UPDATE_SHA="+strings.TrimPrefix(a.Digest, "sha256:"))
	if err != nil {
		os.RemoveAll(dir)
	}
	return err
}
