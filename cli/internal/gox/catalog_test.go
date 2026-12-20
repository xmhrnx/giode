package gox

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Give every constructor and setter arguments of their actual Go types.
// Translation alone cannot detect a missing void setter or an embedded
// method that changes the tag's result type. No widgets need to be run.
func TestCatalogAgainstGoAPI(t *testing.T) {
	if testing.Short() {
		t.Skip("requires compiled framework packages")
	}
	fset := token.NewFileSet()
	imp := frameworkImporter(t, fset)
	pkg := types.NewPackage("example", "example")
	arg := func(typ types.Type) string {
		name := fmt.Sprintf("arg%d", pkg.Scope().Len())
		pkg.Scope().Insert(types.NewVar(token.NoPos, pkg, name, typ))
		return name
	}

	var src strings.Builder
	src.WriteString("package example\nfunc example() {\n")
	for _, c := range Constructors {
		if c.Name == "Form" {
			continue // Synthetic tag, covered by TestFormControls.
		}
		sig := constructorSignature(t, imp, c)
		result := sig.Results().At(0).Type()
		var attrs []string
		for i, name := range c.Params {
			if c.StyleIndex >= 0 && i >= c.StyleIndex {
				i++
			}
			attrs = append(attrs, name+"={"+arg(sig.Params().At(i).Type())+"}")
		}
		if c.StyleIndex >= 0 {
			attrs = append(attrs, "style={{Gap: 5}}")
		}
		if c.Variadic != "" {
			last := sig.Params().At(sig.Params().Len() - 1)
			attrs = append(attrs, c.Variadic+"={"+arg(last.Type())+"}")
		}
		for _, method := range slices.Concat(c.Fluent, c.Void) {
			if c.parameter(method) != "" || method == "Style" {
				continue // Constructor arguments and style take precedence.
			}
			fn, _, _ := types.LookupFieldOrMethod(result, true, nil, method)
			if fn == nil {
				t.Fatalf("%s has no %s", c.Name, method)
			}
			setter := fn.Type().(*types.Signature)
			var args []string
			for param := range setter.Params().Variables() {
				args = append(args, arg(param.Type()))
			}
			if setter.Variadic() {
				args[len(args)-1] += "..."
			}
			prop := strings.ToLower(method[:1]) + method[1:]
			attrs = append(attrs, prop+"={"+strings.Join(args, ",")+"}")
		}
		src.WriteString(arg(result) + " = <" + c.Name + " " + strings.Join(attrs, " ") + " />\n")
	}
	src.WriteString("}\n")
	path := filepath.Join(t.TempDir(), "catalog.gox")
	out, err := Generate(path, []byte(src.String()), nil)
	if err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(fset, "catalog.go", out, 0)
	if err != nil {
		t.Fatal(err)
	}
	cfg := types.Config{Importer: imp, Error: func(err error) { t.Error(err) }}
	if err := types.NewChecker(&cfg, fset, pkg, nil).Files([]*ast.File{file}); err != nil {
		t.Fatal(err)
	}
}

func frameworkImporter(t *testing.T, fset *token.FileSet) types.Importer {
	t.Helper()
	cmd := exec.Command("go", "list", "-buildvcs=false", "-deps", "-export",
		"-f", "{{if .Export}}{{.ImportPath}} {{.Export}}{{end}}", giodePath, nativePath+"/...", webviewPath, formPath)
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			t.Log(string(exit.Stderr))
		}
		t.Fatal(err)
	}
	archives := make(map[string]string)
	for line := range strings.Lines(string(out)) {
		path, archive, ok := strings.Cut(strings.TrimSpace(line), " ")
		if ok {
			archives[path] = archive
		}
	}
	return importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(archives[path])
	})
}

func constructorSignature(t *testing.T, imp types.Importer, c Constructor) *types.Signature {
	t.Helper()
	module, name := giodePath, c.Name
	switch {
	case c.Name == "WebView":
		module, name = webviewPath, "New"
	case strings.HasPrefix(c.Name, "native."):
		module, name = nativeTarget(c.Name)
	}
	pkg, err := imp.Import(module)
	if err != nil {
		t.Fatal(err)
	}
	head, member, qualified := strings.Cut(name, ".")
	obj := pkg.Scope().Lookup(head)
	if obj != nil && qualified {
		obj, _, _ = types.LookupFieldOrMethod(obj.Type(), true, pkg, member)
	}
	if obj == nil {
		t.Fatalf("missing constructor %s", c.Name)
	}
	return obj.Type().Underlying().(*types.Signature)
}

// Type-check the actual GOX examples against the framework, including the
// implicit form import, bound callbacks and custom field getters.
func TestFormsDocumentation(t *testing.T) {
	if testing.Short() {
		t.Skip("requires compiled framework packages")
	}
	doc, err := os.ReadFile("../../../docs/forms.md")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	cfg := types.Config{Importer: frameworkImporter(t, fset)}
	examples := strings.Split(string(doc), "```gox tab=\"GOX\"\n")[1:]
	if len(examples) == 0 {
		t.Fatal("missing GOX forms examples")
	}
	for i, chunk := range examples {
		body, _, _ := strings.Cut(chunk, "\n```")
		src := "package example\n"
		if strings.HasPrefix(body, "import ") {
			line, rest, _ := strings.Cut(body, "\n")
			src += line + "\n"
			body = rest
		}

		save := "func save(map[string]string) {}"
		if strings.Contains(body, "err := save(") {
			save = "func save(map[string]string) error {return nil}"
		}
		// Each example assigns the completed view on a top-level line.
		var result string
		for line := range strings.Lines(body) {
			if name, _, ok := strings.Cut(line, " := <"); ok && token.IsIdentifier(name) {
				result = name
			}
		}
		src += save + "\nfunc example(){\n" + body + "\n_ = " + result + "\n}"
		path := filepath.Join(t.TempDir(), fmt.Sprintf("form%d.gox", i))
		out, err := Generate(path, []byte(src), nil)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, path, out, 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := cfg.Check("example", fset, []*ast.File{file}, nil); err != nil {
			t.Errorf("example %d: %v\n%s", i+1, err, out)
		}
	}
}
