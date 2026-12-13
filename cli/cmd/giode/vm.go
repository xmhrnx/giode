package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/xmhrnx/giode/v2/cli/internal/config"
	"github.com/xmhrnx/giode/v2/cli/internal/devtools"
)

func runVM(dir string, args []string) error {
	c, err := loadProject(dir)
	if err != nil {
		return err
	}
	err = launchVM(c, args)
	if !errors.Is(err, errNativeDev) {
		return err
	}
	fmt.Fprintln(os.Stderr, "giode dev -vm: switching to native giode dev (rebuild and restart on save)")
	return watchDesktop(dir, args, true, false)
}

var errNativeDev = errors.New("native development required")

func launchVM(c *config.Config, args []string) error {
	tmp, err := os.MkdirTemp("", "giode-vm-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	fmt.Println("Building VM host…")
	bin, err := buildVM(ctx, c, tmp)
	if ctx.Err() != nil {
		return nil
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "giode dev -vm:", err)
		return errNativeDev
	}
	fmt.Printf("Watching %s (VM)\n", c.Dir)
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = c.Dir
	cmd.Env = append(os.Environ(), "GIODE_DEVTOOLS=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = cmd.Run()
	if ctx.Err() != nil {
		return nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == devtools.VMFallback {
		return errNativeDev
	}
	return err
}

func buildVM(ctx context.Context, c *config.Config, tmp string) (string, error) {
	gb, err := prepareGio(c, "desktop")
	if err != nil {
		return "", err
	}
	defer gb.cleanup()
	// Only this development host needs the interpreter. Resolve its
	// dependencies against a private modfile even with Gio patches off.
	if gb.modfile == "" {
		root := moduleRoot(c.Dir)
		for _, name := range []string{"go.mod", "go.sum"} {
			data, err := os.ReadFile(filepath.Join(root, name))
			if name == "go.sum" && os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return "", err
			}
			if err := os.WriteFile(filepath.Join(tmp, name), data, 0600); err != nil {
				return "", err
			}
		}
		gb.modfile = filepath.Join(tmp, "go.mod")
	}
	flags := append(gb.goArgs(), "-mod=mod")
	files, err := devtools.Launcher(ctx, devtools.Host{
		Dir: c.Dir, Entry: pkgPath(c), Temp: tmp, Flags: flags, Tags: gb.tags,
	})
	if err != nil {
		return "", err
	}
	bin := filepath.Join(tmp, binaryName(c))
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	args := []string{"build", "-o", bin, "-ldflags", desktopLdflags(c, hostTarget())}
	args = append(args, flags...)
	args = append(args, files...)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = c.Dir
	cmd.Stderr = os.Stderr
	if err := run(cmd); err != nil {
		return "", fmt.Errorf("building VM host (requires Giode with cli/devvm): %w", err)
	}
	return bin, nil
}
