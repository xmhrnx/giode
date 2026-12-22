//go:build !android

package autoupdate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStores(t *testing.T) {
	for _, key := range []string{"SNAP", "FLATPAK_ID", "SNAP_NAME"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "installed")
			if !Managed() {
				t.Fatal("store install was not detected")
			}
		})
	}
}
func TestStage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test")
	p, err := os.ReadFile(executable())
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, p, 0700); err != nil {
		t.Fatal(err)
	}
	if err = stageBinary(path, strings.NewReader("invalid")); err == nil {
		t.Fatal("accepted a bad executable")
	}
	if err = replace(path, executable()); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(path); err != nil || st.Size() != int64(len(p)) || st.Mode().Perm() != 0700 {
		t.Fatal(st, err)
	}
}
