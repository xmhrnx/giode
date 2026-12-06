//go:build linux && !android

package files

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/xmhrnx/giode/v2/app"
)

func TestSaveToDownloads(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	os.MkdirAll(filepath.Join(home, ".config"), 0o755)
	os.WriteFile(filepath.Join(home, ".config", "user-dirs.dirs"), []byte(`XDG_DOWNLOAD_DIR="$HOME/Téléchargements"`+"\n"), 0o644)
	src := filepath.Join(t.TempDir(), "photo.jpg")
	os.WriteFile(src, []byte("jpeg"), 0o644)

	a := app.New(app.Config{Title: "Easy/Send"})
	got, err := SaveToDownloads(context.Background(), a, src, "")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "Téléchargements", "Easy-Send", "photo.jpg"); got != want {
		t.Errorf("saved to %s, want %s", got, want)
	}
	again, _ := SaveToDownloads(context.Background(), a, src, "Inbox")
	again2, _ := SaveToDownloads(context.Background(), a, src, "Inbox")
	if filepath.Base(again) != "photo.jpg" || filepath.Base(again2) != "photo (2).jpg" {
		t.Errorf("second copy named %s, then %s", again, again2)
	}
	if b, _ := os.ReadFile(again2); string(b) != "jpeg" {
		t.Errorf("copy holds %q", b)
	}
}
