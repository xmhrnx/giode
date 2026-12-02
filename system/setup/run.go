package setup

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func sleep(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

// runSetup runs the embedded NSIS setup silently with c's choices and
// reports progress by what it wrote into dir, against the installed
// size. Off Windows it pretends.
func (i *Installer) runSetup(dir string, c Choices, progress func(float64)) error {
	if !onWindows {
		return simulate(progress)
	}
	exe, err := i.extractSetup()
	if err != nil {
		return err
	}
	defer os.RemoveAll(filepath.Dir(exe))
	done := make(chan struct{})
	go func() {
		total := float64(max(i.Info.SizeKB, 1) * 1024)
		t := time.NewTicker(150 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				progress(min(0.98, float64(dirSize(dir))/total))
			}
		}
	}()
	err = runElevated(exe, i.args(c), i.Info.PerMachine)
	close(done)
	if err != nil {
		return err
	}
	progress(1)
	return nil
}

// extractSetup writes the embedded setup to a folder of its own.
func (i *Installer) extractSetup() (string, error) {
	b, err := fs.ReadFile(i.payload, "setup.exe")
	if err != nil {
		return "", fmt.Errorf("setup: the setup program is missing: %w", err)
	}
	tmp, err := os.MkdirTemp("", "giode-setup-")
	if err != nil {
		return "", err
	}
	exe := filepath.Join(tmp, "setup.exe")
	return exe, os.WriteFile(exe, b, 0o755)
}

// dirSize adds up the sizes of the files under dir.
func dirSize(dir string) int64 {
	var n int64
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

// Launch starts the installed app from dir, as the finish page's
// Launch does.
func (i *Installer) Launch(dir string) error {
	if !onWindows {
		return nil
	}
	cmd := exec.Command(filepath.Join(dir, i.Info.Exe))
	cmd.Dir = dir
	return cmd.Start()
}
