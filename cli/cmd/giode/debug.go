package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const debugUsage = `giode debug [-C directory] [-o binary] [-- app arguments]

Compile with optimizations and inlining disabled and open Delve. Set breakpoints
using the original GOX file and line. Use -o to build a debug binary only.`

func cmdDebug(args []string) error {
	fs := flags("debug", debugUsage)
	dir := fs.String("C", ".", "project directory")
	output := fs.String("o", "", "write a debug binary without launching Delve")
	if err := fs.Parse(args); err != nil {
		return err
	}
	c, err := loadProject(*dir)
	if err != nil {
		return err
	}
	gb, err := prepareGio(c, "desktop")
	if err != nil {
		return err
	}
	defer gb.cleanup()
	clean, err := prepareOverlay(c, nil)
	if err != nil {
		return err
	}
	defer clean()
	tmp, err := os.MkdirTemp("", "giode-debug-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "app")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if *output != "" {
		bin, err = filepath.Abs(*output)
		if err != nil {
			return err
		}
	}
	build := []string{"build", "-gcflags=all=-N -l", "-o", bin, "-ldflags", desktopLdflags(c, hostTarget())}
	build = append(build, gb.goArgs()...)
	cmd := exec.Command("go", append(build, pkgPath(c))...)
	cmd.Dir = c.Dir
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	if err = run(cmd); err != nil || *output != "" {
		return err
	}
	dlv := exec.Command("dlv", append([]string{"exec", bin, "--"}, fs.Args()...)...)
	dlv.Dir = c.Dir
	dlv.Stdin = os.Stdin
	dlv.Stdout = os.Stdout
	dlv.Stderr = os.Stderr
	return dlv.Run()
}
