package devvm

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xmhrnx/giode/v2/cli/internal/devtools"
)

func TestReloadClippedItems(t *testing.T) {
	export, err := exec.CommandContext(t.Context(), "go", "list", "-export", "-f", "{{.Export}}", "slices").Output()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module demo-app\n")
	write(t, filepath.Join(dir, "main.gox"), `package main
import "slices"
import "github.com/xmhrnx/giode/v2"
func main() {
 items := slices.Clip(load())
 if calls != 1 || cap(items) != 1 {panic("clip evaluated its argument twice or kept spare capacity")}
 giode.New(giode.Config{Title:items[0].Label}).Run(func() giode.Element{return <text>Items</text>})
}`)
	write(t, filepath.Join(dir, "load.go"), `package main
import "demo-app/internal/ig"
var calls int
func load() []*ig.Item {calls++; return ig.Items()}`)
	src, err := devtools.NewSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	m := testMachine(src)
	m.resolver = devtools.NewResolver(map[string]string{"slices": strings.TrimSpace(string(export))})
	for _, label := range []string{"first", "second"} {
		write(t, filepath.Join(dir, "internal", "ig", "items.go"), `package ig
import "slices"
type Item struct { Label string }
func Items() []*Item {
 s := make([]*Item,1,5)
 s[0] = &Item{Label:"`+label+`"}
 return slices.Clip(s)
}`)
		snapshot, err := src.Scan()
		if err != nil {
			t.Fatal(err)
		}
		w, err := m.load(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(w.stop)
		if w.cfg.Title != label || w.view() == nil {
			t.Fatalf("title %q, want %q", w.cfg.Title, label)
		}
	}
}
