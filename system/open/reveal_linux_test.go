//go:build linux && !android

package open

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/godbus/dbus/v5"
)

type fileManager struct{ shown chan []string }

func (m *fileManager) ShowItems(items []string, startupID string) *dbus.Error {
	m.shown <- items
	return nil
}

func TestRevealSelectsFile(t *testing.T) {
	// app.New in another test can already have cached dbus.SessionBus.
	// Start a fresh process so Reveal and the fake file manager both use
	// the private bus, even when the runner has an active desktop session.
	const child = "GIODE_TEST_REVEAL_CHILD"
	if os.Getenv(child) != "1" {
		if _, err := exec.LookPath("dbus-run-session"); err != nil {
			t.Skip("no dbus-run-session")
		}
		cmd := exec.CommandContext(t.Context(), "dbus-run-session", "--", os.Args[0], "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("private D-Bus session: %v\n%s", err, out)
		}
		return
	}

	// A fallback to xdg-open must fail without launching a desktop app.
	t.Setenv("PATH", t.TempDir())
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	const name = "org.freedesktop.FileManager1"
	manager := &fileManager{shown: make(chan []string, 1)}
	if err := conn.Export(manager, "/org/freedesktop/FileManager1", name); err != nil {
		t.Fatal(err)
	}
	if reply, err := conn.RequestName(name, dbus.NameFlagDoNotQueue); err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("request %s: reply %v, error %v", name, reply, err)
	}
	dir := t.TempDir()
	t.Chdir(dir)
	const file = "photo #1.png"
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := Reveal(t.Context(), nil, file); err != nil {
		t.Fatal(err)
	}
	want := (&url.URL{Scheme: "file", Path: filepath.Join(dir, file)}).String()
	select {
	case got := <-manager.shown:
		if len(got) != 1 || got[0] != want {
			t.Fatalf("shown %v, want %s", got, want)
		}
	default:
		t.Fatal("no file selection request")
	}
}
