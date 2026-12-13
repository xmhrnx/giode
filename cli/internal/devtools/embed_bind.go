package devtools

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"reflect"
	"testing/fstest"
)

// EmbeddedFS provides the read-only embed.FS API over the files in a snapshot.
// The standard library exposes no constructor for a linker-created embed.FS.
// The pointer keeps copies comparable and hides the underlying mutable map.
type EmbeddedFS struct {
	files *fstest.MapFS
}

func (e EmbeddedFS) snapshot() fstest.MapFS {
	if e.files == nil {
		return nil
	}
	return *e.files
}

func (e EmbeddedFS) Open(name string) (fs.File, error)          { return e.snapshot().Open(name) }
func (e EmbeddedFS) ReadFile(name string) ([]byte, error)       { return e.snapshot().ReadFile(name) }
func (e EmbeddedFS) ReadDir(name string) ([]fs.DirEntry, error) { return e.snapshot().ReadDir(name) }

// BindEmbeds runs after Go type checking, so the resolver sees the original declarations.
// Keep binary data out of the source and initialize the variables before init.
func (s *Snapshot) BindEmbeds(files fstest.MapFS) (map[string]reflect.Value, error) {
	symbols := map[string]reflect.Value{}
	for name, specs := range s.embeds {
		src := *files[name]
		fset := token.NewFileSet()
		tree, err := parser.ParseFile(fset, name, src.Data, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		file := fset.File(tree.Pos())
		alias := "__giodeAssets"
		for bytes.Contains(src.Data, []byte(alias)) {
			alias += "_"
		}
		var out bytes.Buffer
		cursor := file.Offset(tree.Name.End())
		out.Write(src.Data[:cursor])
		fmt.Fprintf(&out, "; import %s \"giode.dev/assets\"", alias)
		index := 0
		for _, decl := range tree.Decls {
			d, ok := decl.(*ast.GenDecl)
			if !ok || d.Tok != token.VAR {
				continue
			}
			for _, item := range d.Specs {
				spec := item.(*ast.ValueSpec)
				if index == len(specs) || spec.Names[0].Name != specs[index].name {
					continue
				}
				v := specs[index].value()
				index++
				key := fmt.Sprintf("V%d", len(symbols))
				symbols[key] = reflect.ValueOf(v)
				end := file.Offset(spec.End())
				out.Write(src.Data[cursor:end])
				fmt.Fprintf(&out, " = %s.%s", alias, key)
				cursor = end
			}
		}
		if index != len(specs) {
			return nil, fmt.Errorf("%s: missing //go:embed declaration for %s", name, specs[index].name)
		}
		out.Write(src.Data[cursor:])
		src.Data = out.Bytes()
		files[name] = &src
	}
	return symbols, nil
}
