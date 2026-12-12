package devtools

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestInstrumentKeepsSourceLocations(t *testing.T) {
	src := `//go:build linux

package widgets

//go:nosplit
func lowLevel(){}

func external()

func Work(__giodeProfile int) { bad() }
var Later = func() { run() }
`
	out, err := Instrument(".", "view.go", "widgets", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(out), ".Leave()") != 2 || !strings.Contains(string(out), "__giodeProfile_.Enter") {
		t.Fatalf("%s", out)
	}
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "view.go", out, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "bad" {
			if got := fs.Position(id.Pos()).String(); got != "view.go:10:33" {
				t.Errorf("position = %s", got)
			}
		}
		return true
	})
}
