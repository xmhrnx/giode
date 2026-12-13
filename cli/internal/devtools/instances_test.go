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

func TestGenericDependencyWithAppTypes(t *testing.T) {
	fs := token.NewFileSet()
	api, err := parser.ParseFile(fs, "values.go", `package values
type Box[T any] struct{ Value T }
func Pass[T any](x T) T {return x}
func Inspect[T interface{ ID() int }](x T) int {return x.ID()}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	dep, err := new(types.Config).Check("example.org/values", fs, []*ast.File{api}, nil)
	if err != nil {
		t.Fatal(err)
	}
	resolver := &Resolver{native: testImports{"example.org/values": dep}}
	const path = "src/demo/main.go"
	const header = `package main
import v "example.org/values"
type Key string
type Item struct{ Label string ` + "`json:\"label\"`" + `; id Key }
func (Item) ID() int {return 42}
`
	check := func(code string) ([]string, error) {
		files := fstest.MapFS{path: {Data: []byte(header + code)}}
		p, err := parseProgram(files)
		if err != nil {
			t.Fatal(err)
		}
		var exprs []string
		err = p.resolve(resolver, files, func(i instance) error {
			exprs = append(exprs, i.specialization(nil))
			return nil
		})
		return exprs, err
	}
	got, err := check(`
var box v.Box[map[Key][]*Item]
var f = v.Pass(func(in chan *Item) [2]Key{return [2]Key{}})
`)
	if err != nil || len(got) != 2 {
		t.Fatalf("bindings %v, err %v", got, err)
	}
	for _, expr := range got {
		if strings.Contains(expr, "demo.") || !strings.Contains(expr, "Xid string") || !strings.Contains(expr, "json:") {
			t.Fatalf("incorrect host representation %s", expr)
		}
	}
	_, err = check(`
type Link struct { Next *Link }
var loop = v.Pass(Link{})
var method = v.Inspect(Item{})
`)
	if err == nil || !strings.Contains(err.Error(), "recursive app type") || !strings.Contains(err.Error(), "values.Inspect") || !strings.Contains(err.Error(), "main.go:") {
		t.Fatalf("missing binding diagnostics: %v", err)
	}
}
