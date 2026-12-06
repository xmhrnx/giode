package open

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/xmhrnx/giode/v2/app"
)

// With opens files and Folder folders: anything else is an error before
// any app is asked.
func TestChecksPath(t *testing.T) {
	a := app.New(app.Config{})
	dir := t.TempDir()
	if err := With(context.Background(), a, dir); err == nil {
		t.Error("opened a folder with an app")
	}
	if err := With(context.Background(), a, filepath.Join(dir, "missing.pdf")); err == nil {
		t.Error("opened a missing file")
	}
	if err := Folder(context.Background(), a, filepath.Join(dir, "missing")); err == nil {
		t.Error("opened a missing folder")
	}
}

func TestURLSchemes(t *testing.T) {
	a := app.New(app.Config{})
	for _, u := range []string{"file:///etc/passwd", "javascript:alert(1)", "myapp://x"} {
		if err := URL(context.Background(), a, u); err == nil {
			t.Errorf("opened %s", u)
		}
	}
}
