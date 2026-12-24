//go:build (linux && !android) || (darwin && !ios)

package update

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeZip writes entries (name to content; a "->" prefix makes a
// symlink to the rest) into a zip at path.
func writeZip(t *testing.T, path string, entries [][2]string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e[0], Method: zip.Store}
		body := e[1]
		if target, ok := strings.CutPrefix(body, "->"); ok {
			h.SetMode(os.ModeSymlink | 0o777)
			body = target
		} else {
			h.SetMode(0o644)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestUnzipAppLinks(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.zip")
	writeZip(t, good, [][2]string{
		{"My.app/Contents/Frameworks/A.framework/Versions/A/A", "lib"},
		{"My.app/Contents/Frameworks/A.framework/A", "->Versions/A/A"},
	})
	out := filepath.Join(dir, "good")
	app, err := unzipApp(good, out)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(app, "Contents/Frameworks/A.framework/A")); err != nil || string(b) != "lib" {
		t.Fatalf("framework link: %q, %v", b, err)
	}

	// Links leading out of the bundle are refused, so nothing is written
	// through them (outside is a folder of the test's own).
	outside := t.TempDir()
	for _, link := range []string{"../../../" + filepath.Base(outside), outside} {
		root := filepath.Join(filepath.Dir(outside), "x"+filepath.Base(outside))
		bad := filepath.Join(dir, "bad.zip")
		writeZip(t, bad, [][2]string{
			{"My.app/Contents/x", "->" + link},
			{"My.app/Contents/x/evil", "pwned"},
		})
		if _, err := unzipApp(bad, root); err == nil {
			t.Errorf("a link to %q was extracted", link)
		}
		os.RemoveAll(root)
		if _, err := os.Stat(filepath.Join(outside, "evil")); err == nil {
			t.Fatalf("a file was written through a link to %q", link)
		}
	}
}

// TestUnzipAppLinkChain: links that each look inside the bundle by their
// path can lead out of it together.
func TestUnzipAppLinkChain(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.zip")
	writeZip(t, bad, [][2]string{
		{"My.app/d/up", "->../.."},
		{"My.app/d/up/out", "->.."},
		{"My.app/d/up/out/evil", "pwned"},
	})
	if _, err := unzipApp(bad, filepath.Join(dir, "x")); err == nil {
		t.Error("a chain of links out of the bundle was extracted")
	}
	if _, err := os.Stat(filepath.Join(dir, "evil")); err == nil {
		t.Error("a file was written outside the bundle")
	}
}

func TestUnzipAppDotsInName(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.zip")
	writeZip(t, good, [][2]string{{"My.app/Contents/a..b", "x"}})
	app, err := unzipApp(good, filepath.Join(dir, "x"))
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(app, "Contents", "a..b")); err != nil || string(b) != "x" {
		t.Errorf("%q, %v", b, err)
	}
}
