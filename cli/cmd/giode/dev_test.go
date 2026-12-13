package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Build and execute both watch modes without needing a display. The project
// uses a nested main, a GOX view, and a package with a recursive method.
func TestDevProfile(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a desktop app")
	}
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"go.mod": strings.Replace(string(mod), "module "+giodeModule, "module example.org/demo", 1) +
			"\nrequire " + giodeModule + " v2.0.0\nreplace " + giodeModule + " => \"" + filepath.ToSlash(root) + "\"\n",
		"go.sum":                     string(sum),
		"giode.toml":                 "[app]\nname='Demo'\nid='org.giode.demo'\nversion='0.1.0'\npackage='cmd/app'\ngio_patches=false\n",
		"cmd/app/settings/data.toml": "delta = 2",
		"cmd/app/giode_devtools.go":  "package main\nvar app = 1\n",
		"cmd/app/main.go": `package main
import (
 "fmt"
 "example.org/demo/model"
 "github.com/xmhrnx/giode/v2/devtools/profile"
)
func main(){
 r:=profile.Start()
 _=view()
 var m model.Model[int]
 m.Load(2)
 func(){ defer func(){ recover() }(); panic("caught") }()
 r.Stop()
 count,funcs,_:=r.Snapshot(false)
 fmt.Println(count)
 for _,f:=range funcs{fmt.Println(f.Name,f.Source,f.Count)}
}`,
		"cmd/app/view.gox": `package main
func view() any {
 return <text>Demo</text>
}`,
		"internal/ig/items.go": `package ig
import "slices"
import "sync"
type Item struct { Label string; id int }
var Load = sync.OnceValue(func() *Item { return &Item{Label:"cached",id:42} })
func (i *Item) ID() int {return i.id}
type Items []Item
func Get() Items {
 s := make(Items, 2, 15)
 s[0].Label = "one"
 s[1].Label = "two"
 clipped := slices.Clip(s)
 clipped[0].Label = "changed"
 if cap(clipped) != 2 || s[0].Label != "changed" { panic("bad clip") }
 return clipped
}
`,
		"model/model.go": `package model
type Model[T any] struct{}
func (m *Model[T]) Load(n int){if n>0{m.Load(n-1)}}
`,
	}
	for name, src := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "-mod=readonly -buildvcs=false")
	t.Setenv("GOPROXY", "off")
	c, err := loadProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	checkFiles := func(t *testing.T) {
		t.Helper()
		after, err := projectFiles(dir)
		if err != nil || len(after) != len(files) {
			t.Fatalf("project changed: %v %v", after, err)
		}
		for name, want := range files {
			got, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil || string(got) != want {
				t.Fatalf("changed %s: %v", name, err)
			}
		}
	}
	for _, inspect := range []bool{true, false} {
		bin := filepath.Join(t.TempDir(), "demo.exe")
		if err := buildWatched(t.Context(), c, bin, inspect); err != nil {
			t.Fatal(err)
		}
		output, err := exec.Command(bin).CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, output)
		}
		if !inspect {
			if strings.TrimSpace(string(output)) != "0" {
				t.Fatalf("plain watch profiled calls: %s", output)
			}
		} else {
			for _, want := range []string{"6\n", "main.view cmd/app/view.gox:2 1", "model.(*Model).Load model/model.go:3 3", "main.main.func1", "main.main.func2"} {
				if !strings.Contains(string(output), want) {
					t.Errorf("missing %q in %s", want, output)
				}
			}
		}
		checkFiles(t)
	}
	t.Run("VM host", func(t *testing.T) {
		// Run real interpreted workers without requiring a display. Exit
		// deliberately after the worker returns its result.
		const main = "cmd/app/main.go"
		files[main] = `package main
import (
 "embed"
 "io/fs"
 "fmt"
 sl "slices"
 "maps"
 "cmp"
 "sync"
 records "example.org/demo/internal/ig"
 "github.com/xmhrnx/giode/v2"
 "github.com/BurntSushi/toml"
)
//go:embed settings/*.toml
var settings embed.FS

type row struct {id int}
func(r *row) Key()any{return r.id}
func(r *row) Children()[]giode.TreeNode{return nil}
func(r *row) HasChildren()bool{return false}
func main(){
 if cap(sl.Clip(make([]int, 1, 4))) != 1 { panic("native clip") }
 clip := sl.Clip[records.Items]
 if clip(nil) != nil { panic("nil clip") }
 items := sl.Clone(sl.Clip(records.Get()))
 sl.Reverse(items)
 if items[0].Label != "two" || !sl.Contains(items, records.Item{Label:"changed"}) { panic("slice helpers") }
 same := func(a,b records.Item) bool {return a == b}
 match := func(a records.Item) bool {return a.Label == "changed"}
 if !sl.Equal(items, items) || !sl.EqualFunc(items, items, same) { panic("equal") }
 if sl.Index(items, items[1]) != 1 || sl.IndexFunc(items, match) != 1 || !sl.ContainsFunc(items, match) { panic("index") }
 if sl.CompareFunc(items, items, func(a,b records.Item) int {return len(a.Label)-len(b.Label)}) != 0 {panic("compare")}
 if cap(sl.Grow(items,10)) < 12 { panic("grow") }
 item := records.Load()
 if item != records.Load() || item.ID()!=42 {panic("once")}
 var state *giode.State[*records.Item] = giode.NewState(item)
 cloned := maps.Clone(map[string]*records.Item{"a":state.Get()})
 sorted := []*records.Item{cloned["a"], &records.Item{}}
 sl.SortFunc(sorted,func(a,b *records.Item)int{return a.ID()-b.ID()})
 sorted=sl.Delete(sorted,0,1)
 chosen := cmp.Or(sorted[0],item)
 if chosen!=item || chosen.ID()!=42 {panic("native app types")}
 native := sync.OnceValue(func() int{return 40})
 var count *giode.State[int] = giode.NewState(native())
 done:=make(chan int)
 go func(){
  var data map[string]int
  raw,err:=fs.ReadFile(settings,"settings/data.toml")
  if err!=nil{panic(err)}
  _,err=toml.Decode(string(raw), &data)
  if err!=nil{panic(err)}
  count.Update(func(v int)int{return v+data["delta"]})
  var rows []giode.TreeNode
  for i:=0;i<2;i++{ rows=append(rows,&row{id:i}) }
  if rows[0].Key()!=0 || rows[1].Key()!=1 {panic("shared receiver")}
  done<-max(count.Get(),1)
 }()
 fmt.Println("worker result", <-done)
}`
		if err := os.WriteFile(filepath.Join(dir, main), []byte(files[main]), 0644); err != nil {
			t.Fatal(err)
		}
		bin, err := buildVM(t.Context(), c, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, bin)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), "worker result 42") || !strings.Contains(string(out), "expected main to call") {
			t.Fatalf("VM output: %v, %s", err, out)
		}
		checkFiles(t)
	})
}

func TestReleaseWithAsset(t *testing.T) {
	releases := strings.NewReader(`[
 {"tag_name":"apps","assets":[{"name":"demo.zip"}]},
 {"tag_name":"draft","draft":true,"assets":[{"name":"giode_linux_amd64.tar.gz"}]},
 {"tag_name":"v2.1.0","assets":[{"name":"giode_linux_amd64.tar.gz"}]}
 ]`)
	tag, err := releaseWithAsset(releases, "giode_linux_amd64.tar.gz")
	if err != nil || tag != "v2.1.0" {
		t.Fatal(tag, err)
	}
}
