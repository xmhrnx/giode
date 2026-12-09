package share

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"

	"github.com/xmhrnx/giode/v2/app"
)

func TestShareFilesMIME(t *testing.T) {
	for _, tc := range []struct {
		paths []string
		want  string
	}{
		{[]string{"a.jpg", "b.jpg"}, "image/jpeg"},
		{[]string{"a.jpg", "b.png"}, "image/*"},
		{[]string{"a.jpg", "b.pdf"}, "*/*"},
	} {
		if got := (Files{Paths: tc.paths}).mimeType(); got != tc.want {
			t.Errorf("%v: %s, want %s", tc.paths, got, tc.want)
		}
	}
}

func TestShareFile_MissingFile(t *testing.T) {
	err := Share(context.Background(), app.New(app.Config{}), File{Path: "/does/not/exist.wav"})
	if runtime.GOOS == "js" {
		if !errors.Is(err, app.ErrNotSupported) {
			t.Errorf("err = %v, want ErrNotSupported", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), "exist") {
		t.Errorf("err = %v, want a missing-file error", err)
	}
}
