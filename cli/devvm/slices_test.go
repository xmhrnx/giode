package devvm

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xmhrnx/giode/v2/cli/internal/devtools"
)

func sliceResolver(t *testing.T) *devtools.Resolver {
	t.Helper()
	export, err := exec.CommandContext(t.Context(), "go", "list", "-export", "-f", "{{.Export}}", "slices").Output()
	if err != nil {
		t.Fatal(err)
	}
	return devtools.NewResolver(map[string]string{"slices": strings.TrimSpace(string(export))})
}

func TestReloadClippedItems(t *testing.T) {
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
	m.resolver = sliceResolver(t)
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

// No native symbols are linked for these operations. Both snapshots must
// use the same host even though MediaItem's layout changes between them.
func TestRecursiveSliceEdits(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module demo-app\n")
	write(t, filepath.Join(dir, "main.gox"), `package main
import (
 sl "slices"
 "demo-app/internal/ig"
 "github.com/xmhrnx/giode/v2"
)
func main() {
 items := ig.Items()
 trim := sl.DeleteFunc[ig.Media]
 if trim(nil, nil) != nil { panic("nil became non-nil") }
 orig := items
 items = trim(items, func(v ig.MediaItem) bool {return v.Label == "drop"})
 if len(items)!=2 || items[0].Label!="first" || items[1].Label!="last" {panic("unstable delete")}
 if cap(items)!=cap(orig) || &items[0]!=&orig[0] {panic("replaced backing array")}
 if orig[2].Children!=nil || orig[2].Label!="" { panic("deleted tail retained data") }

 ptrs := []*ig.MediaItem{&items[0],&items[0],&items[1]}
 compact := sl.Compact(ptrs)
 if len(compact)!=2 || ptrs[2]!=nil {panic("compact tail")}
 shortened := sl.Delete(compact,0,1)
 if len(shortened)!=1 || compact[1]!=nil {panic("delete tail")}
 label := shortened[0].Children[0].Label
 giode.New(giode.Config{Title:label}).Run(func() giode.Element{return <text>{label}</text>})
}`)
	src, err := devtools.NewSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	m := testMachine(src)
	m.resolver = sliceResolver(t)
	for _, label := range []string{"First", "Second"} {
		write(t, filepath.Join(dir, "internal/ig/items.go"), `package ig
import "slices"
type MediaItem struct { Label string; Children []MediaItem; `+label+` int }
type Media []MediaItem
func Items() Media {
 items:=Media{{Label:"first"},{Label:"drop"},{Label:"drop"},{Label:"gone"},{Label:"last",Children:[]MediaItem{{Label:"`+label+`"}}}}
 calls:=0
 kept:=slices.DeleteFunc(items,func(v MediaItem)bool{calls++;return v.Label=="gone"})
 if calls!=5 || len(kept)!=4 || items[4].Children!=nil {panic("bad predicate or retained child")}
 return slices.CompactFunc(kept,func(a,b MediaItem)bool{return a.Label==b.Label})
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
