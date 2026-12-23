package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/xmhrnx/giode/v2/cli/internal/heapview"
)

func TestMemoryOptions(t *testing.T) {
	for _, args := range [][]string{{"-interval", "0s"}, {"-rate", "-1"}, {"-sort", "invalid"}, {"-top", "0"}, {"-html", "same.pprof", "same.pprof"}, {"-sort", "growth", "missing.pprof"}} {
		if err := cmdMemory(args); err == nil {
			t.Error("accepted", args)
		}
	}
}

func TestOptimizedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a desktop command")
	}
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":                        strings.Replace(string(mod), "module "+giodeModule, "module example.org/memtest", 1) + "\nrequire " + giodeModule + " v2.0.0\nreplace " + giodeModule + " => \"" + filepath.ToSlash(root) + "\"\n",
		"go.sum":                        string(sum),
		"giode.toml":                    "[app]\nname='Sample'\nid='org.giode.memtest'\nversion='0.1.0'\npackage='cmd/app'\ngio_patches=false\n",
		"cmd/app/giode_heap_capture.go": "package main\nvar cache []byte\n",
		"cmd/app/main.gox": `package main
import (
 "os"
 "time"
 "github.com/xmhrnx/giode/v2/devtools/memory"
)
func label() any { return <text>Memory</text> }
func load(){
 cache=make([]byte,8<<20)
 memory.TrackSlice("preview.pixels",cache)
}
func main() {
 load()
 for start:=time.Now();time.Since(start)<15*time.Second;time.Sleep(20*time.Millisecond){
  if _,err:=os.Stat(os.Args[1]);err==nil{return}
 }
 panic("no profile")
}`,
	}
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOFLAGS", "-mod=readonly -buildvcs=false")
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	cfg, err := loadProject(dir)
	if err != nil {
		t.Fatal(err)
	}
	src, err := heapview.OpenSources(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	out := filepath.Join(t.TempDir(), "heap.pprof")
	opts := memoryOptions{gc: true, rate: 8192, interval: 150 * time.Millisecond, output: out}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err = runMemory(ctx, cfg, opts, []string{out}, src, func(*heapview.Snapshot) error { return nil }); err != nil {
		t.Fatal(err)
	}
	s, err := heapview.Load(out, src)
	if err != nil {
		t.Fatal(err)
	}
	report := heapview.Compare(s, nil, src, "live", true)
	if len(report.Rows) == 0 {
		t.Fatal("missing project allocations")
	}
	first := report.Rows[0]
	if first.Function != "main.load" || first.File != "cmd/app/main.gox" || first.Line != 9 || first.Target != "cache" || first.Live < 8<<20 {
		t.Fatal(first)
	}
	if len(s.Variables) != 1 || s.Variables[0].Name != "preview.pixels" || s.Variables[0].Bytes != 8<<20 || s.Variables[0].Line != 10 {
		t.Fatal(s.Variables)
	}
	if runtime.GOOS == "linux" && s.Resident == 0 {
		t.Fatal("missing process RAM")
	}
	if entries, err := os.ReadDir(filepath.Join(dir, "cmd/app")); err != nil || len(entries) != 2 {
		t.Fatal("overlay left files", entries, err)
	}
	for name, body := range files {
		if got, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(got) != body {
			t.Fatal("modified", name, err)
		}
	}
}
