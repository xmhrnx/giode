package transfer

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestResume(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			if r.Header.Get("Range") != "bytes=3-" || r.Header.Get("If-Range") != "\"a\"" {
				t.Error("range")
			}
			w.Header().Set("Content-Range", "bytes 3-5/6")
			w.WriteHeader(206)
			io.WriteString(w, "def")
		case "HEAD":
			w.Header().Set("Upload-Offset", "3")
		case "PATCH":
			b, _ := io.ReadAll(r.Body)
			if string(b) != "def" {
				t.Error(string(b))
			}
			w.Header().Set("Upload-Offset", "6")
		}
	}))
	defer s.Close()
	p := filepath.Join(t.TempDir(), "out")
	os.WriteFile(p+".part", []byte("abc"), 0600)
	os.WriteFile(p+".part.etag", []byte(s.URL+"\n\"a\""), 0600)
	m := Manager{}
	if err := m.Download(t.Context(), s.URL, p); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(p); err != nil || string(b) != "abcdef" {
		t.Fatal(string(b), err)
	}
	if err := m.Upload(t.Context(), s.URL, p); err != nil {
		t.Fatal(err)
	}
}
