//go:build !windows

package setup

import (
	"fmt"
	"os"
	"os/exec"
)

// runElevated is Windows'; elsewhere the setup is only simulated.
func runElevated(exe string, args []string, elevated bool) error {
	return runPlain(exe, args)
}

// fail prints err and exits.
func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// runPlain runs exe with args and waits; its exit code is an error.
func runPlain(exe string, args []string) error {
	if err := exec.Command(exe, args...).Run(); err != nil {
		return fmt.Errorf("setup: the installation failed: %w", err)
	}
	return nil
}
