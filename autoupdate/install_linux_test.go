//go:build !android

package autoupdate

import (
	"archive/tar"
	"bytes"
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

func TestPortableDeb(t *testing.T) {
	for _, name := range []string{"./usr/bin/coffer", "usr/bin/coffer", "../../usr/bin/coffer", "usr/bin/other"} {
		var archive, dst bytes.Buffer
		w := tar.NewWriter(&archive)
		if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0755, Size: 3, Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		w.Write([]byte("app"))
		w.Close()
		err := extractDeb(&archive, &dst, "coffer")
		valid := name == "./usr/bin/coffer" || name == "usr/bin/coffer"
		if valid != (err == nil) || valid != (dst.String() == "app") {
			t.Fatal(name, err)
		}
	}
}
