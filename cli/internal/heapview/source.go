package heapview

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2/cli/internal/gox"
	"golang.org/x/mod/modfile"
)

// Sources resolves both -trimpath module names and absolute line directives.
// A profile may come from another computer. Only read files in this checkout.
type Sources struct {
	root   *os.Root
	module string
	files  map[string]map[int]string
}

func OpenSources(dir string) (*Sources, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	data, _ := root.ReadFile("go.mod")
	return &Sources{root: root, module: modfile.ModulePath(data), files: make(map[string]map[int]string)}, nil
}
func (s *Sources) Close() error { return s.root.Close() }

func (s *Sources) local(file string) (string, bool) {
	var rel string
	switch {
	case s.module != "" && strings.HasPrefix(file, s.module+"/"):
		rel = strings.TrimPrefix(file, s.module+"/")
	case filepath.IsAbs(file):
		var err error
		rel, err = filepath.Rel(s.root.Name(), file)
		if err != nil {
			return "", false
		}
	default:
		return "", false
	}
	if !filepath.IsLocal(rel) || (!strings.HasSuffix(rel, ".go") && !strings.HasSuffix(rel, ".gox")) {
		return "", false
	}
	return filepath.ToSlash(filepath.Clean(rel)), true
}

func (s *Sources) target(file string, line int) string {
	lines, ok := s.files[file]
	if !ok {
		if src, err := s.root.ReadFile(file); err == nil {
			lines = assignments(file, src)
		}
		s.files[file] = lines
	}
	return lines[line]
}

// Keep only names, never index expressions or literal keys. A heap sample
// identifies a line, not the precise subexpression or the object's owner.
func nameOf(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Ident:
		if x.Name != "_" {
			return x.Name
		}
	case *ast.SelectorExpr:
		if name := nameOf(x.X); name != "" {
			return name + "." + x.Sel.Name
		}
	case *ast.IndexExpr:
		if name := nameOf(x.X); name != "" {
			return name + "[…]"
		}
	case *ast.ParenExpr:
		return nameOf(x.X)
	case *ast.StarExpr:
		if name := nameOf(x.X); name != "" {
			return "*" + name
		}
	}
	return ""
}

func assignments(file string, src []byte) map[int]string {
	if strings.HasSuffix(file, ".gox") {
		// Parse the translated expressions, using GOX line directives to
		// associate bindings with their original Go or markup locations.
		src = gox.AnalysisSource(file, src)
		if src == nil {
			return nil
		}
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	lines := map[int]string{}
	bind := func(names []string, values []ast.Expr) {
		for i, v := range values {
			name := strings.Join(names, ", ")
			if len(names) == len(values) {
				name = names[i]
			}
			ast.Inspect(v, func(node ast.Node) bool {
				if node == nil {
					return false
				}
				line := fset.Position(node.Pos()).Line
				if old, ok := lines[line]; ok && old != name {
					lines[line] = ""
				} else {
					lines[line] = name
				}
				_, closure := node.(*ast.FuncLit)
				return !closure
			})
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		var names []string
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				names = append(names, nameOf(lhs))
			}
			bind(names, x.Rhs)
		case *ast.ValueSpec:
			for _, ident := range x.Names {
				names = append(names, nameOf(ident))
			}
			bind(names, x.Values)
		}
		return true
	})
	return lines
}
