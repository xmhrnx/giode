package transfer

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestResumeRejectsChangedEntity(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"new"`)
		w.Header().Set("Content-Range", "bytes 3-5/6")
		w.WriteHeader(http.StatusPartialContent)
		io.WriteString(w, "def")
	}))
	defer s.Close()
	path := filepath.Join(t.TempDir(), "file")
	for name, value := range map[string]string{path: "old", path + ".part": "abc", path + ".part.etag": s.URL + "\n" + `"old"`} {
		if err := os.WriteFile(name, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := (Manager{}).Download(t.Context(), s.URL, path); err == nil {
		t.Fatal("accepted mixed entity versions")
	}
	for name, want := range map[string]string{path: "old", path + ".part": "abc"} {
		if got, err := os.ReadFile(name); err != nil || string(got) != want {
			t.Fatalf("%s contains %q, want %q, error %v", name, got, want, err)
		}
	}
}

// A download interrupted between its last byte and the rename leaves a
// complete .part, whose next range the server can't satisfy.
func TestResumeCompletePart(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"a"`)
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader("abcdef"))
	}))
	defer s.Close()
	path := filepath.Join(t.TempDir(), "file")
	for name, value := range map[string]string{path + ".part": "abcdef", path + ".part.etag": s.URL + "\n" + `"a"`} {
		if err := os.WriteFile(name, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := (Manager{}).Download(t.Context(), s.URL, path); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "abcdef" {
		t.Fatalf("downloaded %q, %v", got, err)
	}
}
