package devtools

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
	"testing/fstest"
)

type testImports map[string]*types.Package

func (pkgs testImports) Import(path string) (*types.Package, error) { return pkgs[path], nil }

func TestNativeInstances(t *testing.T) {
	fs := token.NewFileSet()
	api, err := parser.ParseFile(fs, "api.go", `package api
type State[T any] struct{}
func NewState[T any](v T)*State[T]{return nil}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(types.Config).Check("external/api", fs, []*ast.File{api}, nil)
	if err != nil {
		t.Fatal(err)
	}
	resolver := &Resolver{native: testImports{"external/api": pkg}}
	const path = "src/demo/main.go"
	const code = `package main
import x "external/api"
import "demo/model"
var first *x.State[int] = x.NewState(model.Initial)
var second = x.NewState[int](5)
`
	cached := &fstest.MapFile{Data: []byte(code)}
	files := fstest.MapFS{path: cached, "src/demo/model/init.go": {Data: []byte("package model; const Initial = 4")}}
	var names []string
	err = resolver.Rewrite(files, func(pkg, symbol string) bool {
		if pkg != "external/api/api" {
			t.Errorf("unexpected package %s", pkg)
		}
		names = append(names, symbol)
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(cached.Data) != code {
		t.Fatal("rewrote cached file")
	}
	if len(names) != 3 || names[1] != names[2] || strings.Contains(string(files[path].Data), "[int]") {
		t.Fatalf("instances %v in %s", names, files[path].Data)
	}
	files[path] = cached
	if err := resolver.Rewrite(files, func(string, string) bool { return false }); err == nil || !strings.Contains(err.Error(), "api.State[int]") {
		t.Fatalf("missing specialization: %v", err)
	}
}
