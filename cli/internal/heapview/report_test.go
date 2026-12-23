package heapview

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/pprof/profile"
	"github.com/xmhrnx/giode/v2/devtools/memory"
)

func TestBindings(t *testing.T) {
	got := assignments("page.gox", []byte(`package main
var thumbs = make([]byte, 50)
func screen(){
 card := <box><text>hi</text></box>
 cache.Images = append(cache.Images, card)
 buf := make(
 []byte, 10)
 a:=1; b:=2
 p.items["private"] = card
 _ = func(){
   plainCall()
   local:=read()
 }
}`))
	for line, want := range map[int]string{2: "thumbs", 4: "card", 5: "cache.Images", 6: "buf", 7: "buf", 8: "", 9: "p.items[…]", 11: "", 12: "local"} {
		if got[line] != want {
			t.Errorf("line %d: got %q, want %q (%v)", line, got[line], want, got)
		}
	}
}

func sourceRoot(t *testing.T) *Sources {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{"go.mod": "module app.example/test\n", "cache.go": "package main\nvar buffers = foo()\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s, err := OpenSources(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestApplicationSites(t *testing.T) {
	src := sourceRoot(t)
	leaf := profile.Line{Function: &profile.Function{Name: "bytes.Repeat", Filename: "bytes/bytes.go"}, Line: 50}
	caller := profile.Line{Function: &profile.Function{Name: "main.init", Filename: "app.example/test/cache.go"}, Line: 2}
	sample := func(n int64, lines ...profile.Line) *profile.Sample {
		return &profile.Sample{Value: []int64{1, n, n + 25}, Location: []*profile.Location{{Line: lines}}}
	}
	p := &profile.Profile{
		SampleType: []*profile.ValueType{{Type: "inuse_objects", Unit: "count"}, {Type: "inuse_space", Unit: "bytes"}, {Type: "alloc_space", Unit: "bytes"}},
		Sample:     []*profile.Sample{sample(120, leaf, caller, caller), sample(40, caller), sample(250, leaf)},
	}
	now, err := summarize(p, src)
	if err != nil {
		t.Fatal(err)
	}
	if now.Live != 410 || now.Objects != 3 || now.Alloc != 485 {
		t.Fatal(now.Counts)
	}
	p.Sample = []*profile.Sample{sample(30, caller), sample(300, leaf)}
	before, err := summarize(p, src)
	if err != nil {
		t.Fatal(err)
	}
	before.Variables = []memory.Variable{{Name: "old", Bytes: 45}}
	now.Variables = []memory.Variable{{Name: "new", Bytes: 31}}
	r := Compare(now, before, src, "growth", false)
	if len(r.Rows) != 2 || r.Growth != 80 {
		t.Fatal(r)
	}
	first := r.Rows[0]
	if first.Function != "main.init" || first.File != "cache.go" || first.Target != "buffers" || first.Live != 160 || first.Growth != 130 || len(first.Stack) != 3 || r.Rows[1].Growth != -50 {
		t.Fatalf("%+v", r.Rows)
	}
	if len(r.Measurements) != 2 || r.Measurements[0].Growth != 31 || r.Measurements[1].Growth != -45 {
		t.Fatal(r.Measurements)
	}
	if got := Compare(now, nil, src, "live", true); len(got.Rows) != 1 || got.Rows[0].Live != 160 || got.Live != 410 {
		t.Fatal(got)
	}
	if got := Compare(&Snapshot{}, before, src, "growth", false); len(got.Rows) != 2 || got.Growth != -330 {
		t.Fatal(got)
	}
	if _, err := summarize(&profile.Profile{}, src); err == nil {
		t.Fatal("accepted CPU profile")
	}
}

func TestSourceBoundary(t *testing.T) {
	src := sourceRoot(t)
	for _, file := range []string{"app.example/test/../outside.go", "app.example/test2/cache.go", "app.example/test/config.json", "runtime/proc.go"} {
		if _, ok := src.local(file); ok {
			t.Errorf("accepted %q", file)
		}
	}
	if rel, ok := src.local(filepath.Join(src.root.Name(), "cache.go")); !ok || rel != "cache.go" {
		t.Fatal(rel, ok)
	}
}

func TestReportEscapesNames(t *testing.T) {
	const name = "</script><script>alert(1)</script>"
	s := &Snapshot{}
	s.Variables = []memory.Variable{{Name: name}}
	r := Compare(s, nil, sourceRoot(t), "live", false)
	p := filepath.Join(t.TempDir(), "report.html")
	if err := r.HTML(p); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil || bytes.Contains(data, []byte(name)) || !strings.Contains(string(data), "alert(1)") {
		t.Fatal("invalid report", err)
	}
	if plain("bad\x1b[31m\nname") != "bad [31m name" {
		t.Fatal("unsafe terminal text")
	}
}
