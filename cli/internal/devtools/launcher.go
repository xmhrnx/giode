package devtools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2/cli/internal/gox"
)

// VMFallback is reserved for rejection before a VM window opens. A crash
// later in the session must never silently restart the app in another mode.
const VMFallback = 78

// Host identifies the desktop project and the temporary build directory.
type Host struct {
	Dir, Entry, Temp, Tags string
	Flags                  []string
}

// Launcher builds the native bindings from the selected framework's exports.
// The CLI itself stays independent of Gio and its platform dependencies.
func Launcher(ctx context.Context, h Host) ([]string, error) {
	const root = "github.com/xmhrnx/giode/v2"
	args := append([]string{"list", "-json=Dir,Name,ImportPath,GoFiles"}, h.Flags...)
	args = append(args, root, root+"/ui/styles/properties")
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = h.Dir
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list native Giode packages: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	var b bytes.Buffer
	b.WriteString(`package main
import (
 "errors"
 "log"
 "os"
 "reflect"
 "github.com/xmhrnx/giode/v2"
 "github.com/xmhrnx/giode/v2/cli/devvm"
 "github.com/xmhrnx/giode/v2/ui/styles/properties"
)
func main() {
 symbols := map[string]map[string]reflect.Value{
`)
	for dec.More() {
		var p pkg
		if err := dec.Decode(&p); err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "%q: {\n", p.ImportPath+"/"+p.Name)
		if p.ImportPath == root {
			if _, err := os.Stat(filepath.Join(p.Dir, "cli", "devvm", "workers.go")); os.IsNotExist(err) {
				return nil, fmt.Errorf("VM requires a newer Giode framework. Run go get %s@main", root)
			}
		}
		for _, file := range p.GoFiles {
			tree, err := parser.ParseFile(token.NewFileSet(), filepath.Join(p.Dir, file), nil, parser.SkipObjectResolution)
			if err != nil {
				return nil, err
			}
			bind(&b, p.Name, tree)
		}
		b.WriteString("},\n")
	}
	tags := strings.FieldsFunc(h.Tags, func(r rune) bool { return r == ',' || r == ' ' })
	fmt.Fprintf(
		&b,
		`}
 if err := devvm.Run(%q, %#v, symbols); err != nil {
  if errors.Is(err, devvm.ErrStartup) {
   log.Print(err)
   os.Exit(%d)
  }
  log.Fatal(err)
 }
}
`,
		h.Entry,
		tags,
		VMFallback,
	)
	view, err := gox.Generate("window.gox", window, nil)
	if err != nil {
		return nil, err
	}
	view = bytes.Replace(view, []byte("package devwindow"), []byte("package main"), 1)
	files := []string{filepath.Join(h.Temp, "host.go"), filepath.Join(h.Temp, "window.go")}
	if err := os.WriteFile(files[0], b.Bytes(), 0600); err != nil {
		return nil, err
	}
	return files, os.WriteFile(files[1], view, 0600)
}

func bind(b *bytes.Buffer, pkg string, file *ast.File) {
	add := func(name *ast.Ident, typ bool) {
		if !name.IsExported() {
			return
		}
		expr := pkg + "." + name.Name
		if typ {
			expr = "(*" + expr + ")(nil)"
		}
		fmt.Fprintf(b, "%q:reflect.ValueOf(%s),\n", name.Name, expr)
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && d.Type.TypeParams == nil {
				add(d.Name, false)
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.TypeParams == nil {
						add(s.Name, true)
					}
				case *ast.ValueSpec:
					for _, n := range s.Names {
						add(n, false)
					}
				}
			}
		}
	}
}
