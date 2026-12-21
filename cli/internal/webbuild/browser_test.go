package webbuild

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Set GIODE_TEST_CHROME to a Chromium executable for the live backend test.
// Run the compiled app in a real browser without a JavaScript package manager.
func TestDOMBrowser(t *testing.T) {
	browser := os.Getenv("GIODE_TEST_CHROME")
	if browser == "" || testing.Short() {
		t.Skip("set GIODE_TEST_CHROME to run the browser test")
	}
	out := t.TempDir()
	if err := Build(Options{
		Package: "./testdata/inbox", Output: out, Script: "testdata/check.js",
		Args: []string{"-buildvcs=false", "-tags=giode_html"},
	}); err != nil {
		t.Fatal(err)
	}
	result := make(chan string, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /result", func(w http.ResponseWriter, r *http.Request) {
		result <- r.URL.Query().Get("status")
	})
	mux.Handle("/", http.FileServer(http.Dir(out)))
	server := httptest.NewServer(mux)
	defer server.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, browser, "--headless", "--disable-dev-shm-usage",
		"--user-data-dir="+filepath.Join(t.TempDir(), "profile"), server.URL)
	// Let Chromium finish writing the temporary profile before cleanup.
	cmd.Cancel = func() error {
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
	cmd.WaitDelay = 3 * time.Second
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		t.Fatalf("browser exited early: %v", err)
	case <-ctx.Done():
		t.Error("no result from browser")
	case status := <-result:
		if status != "ok" {
			t.Error(status)
		}
	}
	cancel()
	<-done
}
