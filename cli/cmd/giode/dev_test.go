package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xmhrnx/giode/v2/cli/internal/devtools"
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
		"go.sum":                    string(sum),
		"giode.toml":                "[app]\nname='Demo'\nid='org.giode.demo'\nversion='0.1.0'\npackage='cmd/app'\ngio_patches=false\n",
		"cmd/app/giode_devtools.go": "package main\nvar app = 1\n",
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
		// The watcher reads app code after startup. Even a broken GOX
		// edit must not prevent the native host from building.
		const view = "cmd/app/view.gox"
		files[view] = "package main\nfunc unfinished() {"
		if err := os.WriteFile(filepath.Join(dir, view), []byte(files[view]), 0644); err != nil {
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
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != devtools.VMFallback {
			t.Fatalf("host should request native fallback on startup failure: %v, %s", err, out)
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
