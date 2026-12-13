package devtools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go/token"
	"go/types"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2/cli/internal/gox"
)

const framework = "github.com/xmhrnx/giode/v2"

// Host identifies the desktop project and the temporary build directory.
type Host struct {
	Dir, Entry, Temp, Tags string
	Flags                  []string
}

// Launcher builds the native bindings from the selected framework's exports.
// The CLI itself stays independent of Gio and its platform dependencies.
func Launcher(ctx context.Context, h Host) ([]string, error) {
	tags := strings.FieldsFunc(h.Tags, func(r rune) bool { return r == ',' || r == ' ' })
	entry := h.Entry
	if !filepath.IsAbs(entry) {
		entry = filepath.Join(h.Dir, entry)
	}
	src, err := NewSource(entry, tags)
	if err != nil {
		return nil, err
	}
	snapshot, err := src.Scan()
	if err != nil {
		return nil, err
	}
	input := snapshot.Files
	prog, err := parseProgram(input)
	if err != nil {
		return nil, err
	}
	args := append([]string{"list", "-deps", "-export", "-json=Dir,ImportPath,Standard,Export"}, h.Flags...)
	imports := prog.imports()
	args = append(args, imports...)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = h.Dir
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list native Giode packages: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	exports := map[string]string{}
	standard := map[string]bool{}
	var frameworkDir string
	for dec.More() {
		var p struct {
			Dir, ImportPath, Export string
			Standard                bool
		}
		if err := dec.Decode(&p); err != nil {
			return nil, err
		}
		if p.ImportPath == framework {
			frameworkDir = p.Dir
		}
		exports[p.ImportPath] = p.Export
		standard[p.ImportPath] = p.Standard
	}
	resolver := NewResolver(exports)
	native := bindings{aliases: map[string]string{}, packages: map[string]map[string]string{}}
	for _, name := range imports {
		if standard[name] {
			continue
		}
		pkg, err := resolver.native.Import(name)
		if err != nil {
			return nil, err
		}
		native.bind(pkg)
	}
	if err := prog.resolve(resolver, input, func(i instance) error {
		expr := i.specialization(native.alias)
		native.add(i.pkg, i.symbol, expr, i.isType)
		return nil
	}); err != nil {
		return nil, err
	}
	dir := filepath.Join(frameworkDir, "cli", "internal", "devtools")
	required := "instances.go"
	switch {
	case prog.needsSliceClear:
		dir = filepath.Join(frameworkDir, "cli", "devvm")
		required = "stdlib.go"
	case prog.needsLocalBindings, slices.Contains(imports, "maps"), slices.Contains(imports, "cmp"):
		required = "native_types.go"
	case slices.Contains(imports, "slices"):
		required = "slices.go"
	case len(snapshot.embeds) != 0:
		required = "embed.go"
	}
	if _, err := os.Stat(filepath.Join(dir, required)); os.IsNotExist(err) {
		return nil, fmt.Errorf("VM requires a newer Giode framework. Run go get %s@main", framework)
	}
	var b bytes.Buffer
	b.WriteString(`package main
import (
 "log"
 "reflect"
 "github.com/xmhrnx/giode/v2/cli/devvm"
`)
	for _, name := range slices.Sorted(maps.Keys(native.aliases)) {
		fmt.Fprintf(&b, "%s %q\n", native.aliases[name], name)
	}
	fmt.Fprintf(&b, ")\nfunc main(){\nsymbols:=map[string]map[string]reflect.Value{\n")
	for _, pkg := range slices.Sorted(maps.Keys(native.packages)) {
		fmt.Fprintf(&b, "%q:{\n", pkg)
		for _, symbol := range slices.Sorted(maps.Keys(native.packages[pkg])) {
			fmt.Fprintf(&b, "%q:reflect.ValueOf(%s),\n", symbol, native.packages[pkg][symbol])
		}
		b.WriteString("},\n")
	}
	fmt.Fprintf(&b, "}\nif err:=devvm.Run(%q,%#v,symbols,%#v);err!=nil {log.Fatal(err)}\n}\n", h.Entry, tags, exports)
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

type bindings struct {
	aliases  map[string]string
	packages map[string]map[string]string
}

func (b bindings) alias(pkg *types.Package) string {
	if name := b.aliases[pkg.Path()]; name != "" && name != "_" {
		return name
	}
	name := fmt.Sprintf("pkg%d", len(b.aliases))
	b.aliases[pkg.Path()] = name
	return name
}

func (b bindings) add(pkg *types.Package, name, expr string, typ bool) {
	key := bindingPath(pkg)
	if b.packages[key] == nil {
		b.packages[key] = map[string]string{}
	}
	expr = b.alias(pkg) + "." + expr
	if typ {
		expr = "(*" + expr + ")(nil)"
	}
	b.packages[key][name] = expr
}

func (b bindings) bind(pkg *types.Package) {
	for _, name := range pkg.Scope().Names() {
		if !token.IsExported(name) {
			continue
		}
		obj := pkg.Scope().Lookup(name)
		switch t := obj.Type().(type) {
		case *types.Signature:
			if t.TypeParams().Len() != 0 {
				continue
			}
		case *types.Named:
			if t.TypeParams().Len() != t.TypeArgs().Len() {
				continue
			}
		case *types.Alias:
			if t.TypeParams().Len() != t.TypeArgs().Len() {
				continue
			}
		case *types.Interface:
			if !t.IsMethodSet() {
				continue
			}
		}
		_, isType := obj.(*types.TypeName)
		if isType {
			if it, ok := obj.Type().Underlying().(*types.Interface); ok && !it.IsMethodSet() {
				continue
			}
		}
		b.add(pkg, name, name, isType)
	}
	if b.aliases[pkg.Path()] == "" {
		b.aliases[pkg.Path()] = "_"
	}
}
