package devvm

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/traefik/yaegi/interp"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/cli/internal/devtools"
	"github.com/xmhrnx/giode/v2/cli/internal/scaffold"
	"github.com/xmhrnx/giode/v2/devtools/profile"
)

func testMachine(src *devtools.Source) machine {
	return machine{
		entry: src.Entry,
		symbols: interp.Exports{
			giodePath + "/giode": {
				"Config":    reflect.ValueOf((*giode.Config)(nil)),
				"Element":   reflect.ValueOf((*giode.Element)(nil)),
				"Styles":    reflect.ValueOf((*giode.Styles)(nil)),
				"Text":      reflect.ValueOf(giode.Text),
				"Stack":     reflect.ValueOf(giode.Stack),
				"Button":    reflect.ValueOf(giode.Button),
				"UseGofont": reflect.ValueOf(giode.UseGofont),
			},
		},
	}
}

func write(t testing.TB, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}

func starter(t testing.TB) *devtools.Source {
	t.Helper()
	dir := t.TempDir()
	const module = "example.org/demo"
	err := scaffold.Create(scaffold.Project{Dir: dir, Name: "Demo", Module: module, AppID: "org.example.demo"})
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "go.mod"), "module "+module+"\n")
	src, err := devtools.NewSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func TestStarter(t *testing.T) {
	src := starter(t)
	m := testMachine(src)
	files, err := src.Scan()
	if err != nil {
		t.Fatal(err)
	}
	r := profile.Start()
	defer r.Stop()
	w, err := m.load(files)
	if err != nil {
		t.Fatal(err)
	}
	defer w.stop()
	if w.cfg.Title != "Demo" || len(w.cfg.Icon) == 0 || w.view() == nil {
		t.Fatal("starter did not initialize")
	}
	_, funcs, _ := r.Snapshot(false)
	for _, f := range funcs {
		if f.Name == "main.counterView" && strings.HasPrefix(f.Source, "view.gox:") {
			return
		}
	}
	t.Fatalf("missing GOX function in profiler: %v", funcs)
}

func TestReload(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "cmd", "demo")
	write(t, filepath.Join(root, "go.mod"), "module example.org/demo\n")
	write(t, filepath.Join(dir, "main.go"), `package main
import (
 "github.com/xmhrnx/giode/v2"
 "example.org/demo/model"
)
func main(){
 n:=0
 giode.New(giode.Config{}).Run(func() giode.Element {
  n++
  return model.Label(n)
 })
}`)
	write(t, filepath.Join(dir, "skip_test.gox"), "invalid")
	write(t, filepath.Join(dir, "disabled.gox"), "//go:build disabled\n\npackage main\nfunc bad() { return <bad> }")
	model := filepath.Join(root, "model", "label.gox")
	view := `package model
import "github.com/xmhrnx/giode/v2"
func Label(n int) giode.Element {return <text>Hello {n}</text>}`
	write(t, model, view)
	src, err := devtools.NewSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	m := testMachine(src)
	first, err := src.Scan()
	if err != nil {
		t.Fatal(err)
	}
	active, err := m.load(first)
	if err != nil {
		t.Fatal(err)
	}
	defer active.stop()
	check := func(w *window, want string) {
		t.Helper()
		got := w.view().(interface{ InlineText() string }).InlineText()
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	check(active, "Hello 1")
	if changed, err := src.Scan(); err != nil || changed != nil {
		t.Fatalf("unexpected update: %v %v", changed, err)
	}
	write(t, model, "package model\nfunc bad() {")
	if _, err := src.Scan(); err == nil {
		t.Fatal("expected parse failure")
	}
	write(t, model, strings.Replace(view, "{n}", "{unknown}", 1))
	bad, err := src.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.load(bad); err == nil {
		t.Fatal("expected undefined symbol")
	}
	check(active, "Hello 2")
	write(t, model, strings.Replace(view, "Hello", "Welcome", 1))
	fixed, err := src.Scan()
	if err != nil {
		t.Fatal(err)
	}
	key := "src/example.org/demo/cmd/demo/main.go"
	if first.Files[key] == nil || first.Files[key] != fixed.Files[key] {
		t.Fatal("unchanged file was retranslated")
	}
	next, err := m.load(fixed)
	if err != nil {
		t.Fatal(err)
	}
	defer next.stop()
	check(next, "Welcome 1")
	if _, err := os.Stat(filepath.Join(root, "model", "label_gox.go")); !os.IsNotExist(err) {
		t.Fatal("unexpected sidecar")
	}
}

func TestUnsupportedWork(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.org/app\n")
	src, err := devtools.NewSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		"//go:embed file\nvar ()",
		"//go:embed ../file\nvar file []byte",
	} {
		write(t, filepath.Join(dir, "main.go"), "package main\n"+body)
		if _, err := src.Scan(); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
}

func TestFirstView(t *testing.T) {
	for _, view := range []func() giode.Element{
		func() giode.Element { panic("bad replacement") },
		func() giode.Element { return nil },
	} {
		w := &window{view: view}
		if _, err := w.firstView(); err == nil {
			t.Fatal("accepted a broken replacement")
		}
	}
}

func TestKeyedCallbacksAreLocalToEachLoad(t *testing.T) {
	const pkg = giodePath + "/giode"
	const name = "Keyed__test"
	symbols := interp.Exports{pkg: {name: reflect.ValueOf(giode.Keyed[func() string])}}
	load := func() func(string) string {
		bindings := sessionSymbols(symbols)
		keyed := bindings[pkg][name].Interface().(func(any, any, func() func() string) func() string)
		return func(label string) string {
			return keyed("nav", 1, func() func() string { return func() string { return label } })()
		}
	}
	old := load()
	if old("first") != "first" || old("second") != "first" {
		t.Fatal("same view lost keyed callback")
	}
	next := load()
	if next("new") != "new" || old("third") != "first" {
		t.Fatal("loads shared a callback")
	}
}
