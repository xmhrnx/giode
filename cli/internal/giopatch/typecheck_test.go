package giopatch

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestTypeCheck type checks patched Gio for the platforms whose cgo code
// builds only with their SDKs, taking whatever it uses from C as given.
func TestTypeCheck(t *testing.T) {
	dir := patchedGio(t, All)
	for _, c := range []struct{ name, goos, tags string }{
		{"macos", "darwin", ""},
		{"macos-opengl", "darwin", "nometal"},
		{"ios", "ios", ""},
		// Not iOS with nometal: Gio 0.10.3's gl_ios.go doesn't compile.
		{"android", "android", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			env := append(os.Environ(), "GOOS="+c.goos, "GOARCH=arm64", "CGO_ENABLED=1", "GOFLAGS=-mod=mod", "GOWORK=off")
			cmd := exec.Command("go", "list", "-deps", "-e", "-tags="+c.tags, "-json=ImportPath,Dir,Standard,ImportMap", "./app")
			cmd.Dir, cmd.Env = dir, env
			out, err := cmd.Output()
			if err != nil {
				t.Skipf("go list: %v", err)
			}
			ctx := build.Default
			ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = c.goos, "arm64", true
			ctx.BuildTags = strings.Fields(c.tags)
			im := &cgoImporter{t: t, ctx: ctx, fset: token.NewFileSet(), dirs: map[string]listedPackage{}, done: map[string]*types.Package{}}
			for dec := json.NewDecoder(strings.NewReader(string(out))); ; {
				var p listedPackage
				if err := dec.Decode(&p); errors.Is(err, io.EOF) {
					break
				} else if err != nil {
					t.Fatal(err)
				}
				im.dirs[p.ImportPath] = p
			}
			if _, err := im.check("gioui.org/app"); err != nil {
				t.Error(err)
			}
		})
	}
}

// TestBuild builds patched Gio for the platforms that need no SDK.
func TestBuild(t *testing.T) {
	dir := patchedGio(t, All)
	for _, target := range []string{"windows/amd64", "windows/arm64", "js/wasm"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			goos, goarch, _ := strings.Cut(target, "/")
			cmd := exec.Command("go", "build", "./app")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0", "GOFLAGS=-mod=mod", "GOWORK=off")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}

type listedPackage struct {
	ImportPath, Dir string
	Standard        bool
	ImportMap       map[string]string
}

// cgoImporter type checks packages from source, without running cgo.
type cgoImporter struct {
	t    *testing.T
	ctx  build.Context
	fset *token.FileSet
	dirs map[string]listedPackage
	done map[string]*types.Package
}

type importerFunc func(path string) (*types.Package, error)

func (f importerFunc) Import(path string) (*types.Package, error) { return f(path) }

func (im *cgoImporter) check(path string) (*types.Package, error) {
	if path == "unsafe" {
		return types.Unsafe, nil
	}
	if p := im.done[path]; p != nil {
		return p, nil
	}
	l, ok := im.dirs[path]
	if !ok {
		return nil, errors.New("not listed: " + path)
	}
	bp, err := im.ctx.ImportDir(l.Dir, 0)
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	for _, name := range append(bp.GoFiles, bp.CgoFiles...) {
		f, err := parser.ParseFile(im.fset, filepath.Join(l.Dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	own := path == "gioui.org" || strings.HasPrefix(path, "gioui.org/")
	conf := types.Config{
		FakeImportC:      true,
		IgnoreFuncBodies: !own,
		Sizes:            types.SizesFor("gc", "arm64"),
		Importer: importerFunc(func(p string) (*types.Package, error) {
			if m := l.ImportMap[p]; m != "" {
				p = m
			}
			return im.check(p)
		}),
		Error: func(err error) {
			// What fake C gives has an invalid type.
			if own && !strings.Contains(err.Error(), "invalid type") {
				im.t.Error(err)
			}
		},
	}
	pkg, _ := conf.Check(path, im.fset, files, nil)
	im.done[path] = pkg
	return pkg, nil
}
