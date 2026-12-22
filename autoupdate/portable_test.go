//go:build (linux && !android) || (darwin && !ios) || windows

package autoupdate

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceExecutable(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "giode")
	if err := os.WriteFile(target, data, 0755); err != nil {
		t.Fatal(err)
	}
	if err := stageBinary(target, bytes.NewReader([]byte("invalid"))); err == nil {
		t.Fatal("accepted invalid executable")
	}
	before, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := replace(target, exe); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(target)
	if err != nil || os.SameFile(before, after) || after.Size() != before.Size() || after.Mode().Perm() != before.Mode().Perm() {
		t.Fatal("executable not replaced", err)
	}
}
