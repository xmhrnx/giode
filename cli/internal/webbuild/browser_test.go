package webbuild

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/pion/turn/v5"
	"github.com/xmhrnx/giode/v2/cli/internal/pwa"
)

// Set GIODE_TEST_CHROME to a Chromium executable for the live backend test.
// Run the compiled app in a real browser without a JavaScript package manager.
func TestDOMBrowser(t *testing.T) {
	runBrowser(t, "inbox", "check")
}

func TestBrowserPlatform(t *testing.T) {
	runBrowser(t, "platform", "platform")
}

func runBrowser(t *testing.T, pkg, script string) {
	t.Helper()
	browser := os.Getenv("GIODE_TEST_CHROME")
	if browser == "" || testing.Short() {
		t.Skip("set GIODE_TEST_CHROME to run the browser test")
	}
	args := []string{"-buildvcs=false", "-tags=giode_html"}
	if pkg == "platform" {
		args = append(args, "-ldflags=-X main.relay="+localRelay(t))
	}
	out := t.TempDir()
	if err := Build(Options{
		Package: "./testdata/" + pkg, Output: out, Script: "testdata/" + script + ".js",
		Args: args,
	}); err != nil {
		t.Fatal(err)
	}
	if pkg == "platform" {
		if err := pwa.Make(pwa.App{Name: "Platform", ShareTarget: true, VAPIDPublicKey: "AQID"}, out); err != nil {
			t.Fatal(err)
		}
	}
	result := make(chan string, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /result", func(w http.ResponseWriter, r *http.Request) {
		result <- r.URL.Query().Get("status")
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("code") != "approved" || r.FormValue("code_verifier") == "" {
			http.Error(w, "missing PKCE", 400)
			return
		}
		w.Write([]byte(`{"access_token":"sample","token_type":"Bearer"}`))
	})
	mux.Handle("/", http.FileServer(http.Dir(out)))
	server := httptest.NewServer(mux)
	defer server.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	// A Playwright adapter accepts the same command line on the manual browser matrix.
	cmd := exec.CommandContext(ctx, browser, "--headless", "--disable-dev-shm-usage",
		"--user-data-dir="+filepath.Join(t.TempDir(), "profile"), server.URL)
	// Let Chromium finish writing the temporary profile before cleanup.
	cmd.Cancel = func() error {
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
	cmd.Stderr = os.Stderr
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

// Use only a loopback TURN server. Headless browsers often suppress host
// candidates, and the test should never need a public STUN or TURN service.
func localRelay(t *testing.T) string {
	t.Helper()
	conn, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv, err := turn.NewServer(turn.ServerConfig{
		Realm: "giode.test",
		AuthHandler: func(req *turn.RequestAttributes) (string, []byte, bool) {
			return "test", turn.GenerateAuthKey("test", "giode.test", "local"), req.Username == "test"
		},
		ListenerConfigs: []turn.ListenerConfig{{
			Listener:              conn,
			RelayAddressGenerator: &turn.RelayAddressGeneratorStatic{RelayAddress: net.ParseIP("127.0.0.1"), Address: "127.0.0.1"},
			PermissionHandler:     func(_ net.Addr, ip net.IP) bool { return ip.IsLoopback() },
		}},
	})
	if err != nil {
		conn.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	return "turn:" + conn.Addr().String() + "?transport=tcp"
}

func TestBrowserViewport(t *testing.T) {
	runBrowser(t, "viewport", "viewport")
}
