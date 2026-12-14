//go:build linux && !android

package open

import (
	"bufio"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

type fileManager struct{ shown chan []string }

func (m *fileManager) ShowItems(items []string, startupID string) *dbus.Error {
	m.shown <- items
	return nil
}

func TestRevealSelectsFile(t *testing.T) {
	if _, err := exec.LookPath("dbus-daemon"); err != nil {
		t.Skip("no dbus-daemon")
	}
	cmd := exec.Command("dbus-daemon", "--session", "--nofork", "--print-address=1")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	addr, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", strings.TrimSpace(addr))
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
	if _, err := conn.RequestName(name, dbus.NameFlagDoNotQueue); err != nil {
		t.Fatal(err)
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
