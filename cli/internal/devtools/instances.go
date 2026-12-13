package devtools

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing/fstest"
)

// A generic function has no reflect.Value until Go instantiates it. Use the
// same type inference at host build time and after each edit. Only the native
// imports are cached across edits, never the application's syntax or types.
type Resolver struct {
	native types.Importer
}

func NewResolver(exports map[string]string) *Resolver {
	return &Resolver{native: importer.ForCompiler(token.NewFileSet(), "gc", func(name string) (io.ReadCloser, error) {
		file, ok := exports[name]
		if !ok {
			return nil, fmt.Errorf("package %s was not linked into the VM host", name)
		}
		return os.Open(file)
	})}
}

type program struct {
	fs                 *token.FileSet
	packages           map[string][]*ast.File
	checked            map[string]*types.Package
	native             types.Importer
	needsLocalBindings bool
	needsSliceClear    bool
	info               types.Info
}

func parseProgram(files fstest.MapFS) (*program, error) {
	p := &program{
		fs:       token.NewFileSet(),
		packages: map[string][]*ast.File{},
		checked:  map[string]*types.Package{},
		info: types.Info{
			Types:     map[ast.Expr]types.TypeAndValue{},
			Instances: map[*ast.Ident]types.Instance{},
			Uses:      map[*ast.Ident]types.Object{},
		},
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		tree, err := parser.ParseFile(p.fs, name, files[name].Data, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		pkg := strings.TrimPrefix(path.Dir(name), "src/")
		p.packages[pkg] = append(p.packages[pkg], tree)
	}
	return p, nil
}

func (p *program) imports() []string {
	paths := map[string]bool{framework: true, framework + "/ui/styles/properties": true}
	for _, files := range p.packages {
		for _, tree := range files {
			for _, spec := range tree.Imports {
				name, _ := strconv.Unquote(spec.Path.Value)
				if p.packages[name] == nil && name != "C" {
					paths[name] = true
				}
			}
		}
	}
	return slices.Sorted(maps.Keys(paths))
}

func (p *program) Import(name string) (*types.Package, error) {
	if p.packages[name] == nil {
		return p.native.Import(name)
	}
	if pkg, ok := p.checked[name]; ok {
		if pkg == nil {
			return nil, fmt.Errorf("import cycle involving %s", name)
		}
		return pkg, nil
	}
	p.checked[name] = nil
	// Gather all instances even if an unrelated expression is incomplete.
	// The interpreter reports errors in the actual executable source.
	cfg := types.Config{Importer: p, Error: func(error) {}}
	pkg, err := cfg.Check(name, p.fs, p.packages[name], &p.info)
	p.checked[name] = pkg
	return pkg, err
}

type instance struct {
	pkg          *types.Package
	name, symbol string
	isType       bool
	args         []types.Type
}

func (i instance) specialization(q types.Qualifier) string {
	var args []string
	for _, t := range i.args {
		args = append(args, types.TypeString(t, q))
	}
	return i.name + "[" + strings.Join(args, ",") + "]"
}

func (r *Resolver) Rewrite(files fstest.MapFS, linked func(pkg, symbol string) bool) error {
	p, err := parseProgram(files)
	if err != nil {
		return err
	}
	return p.resolve(r, files, func(i instance) error {
		if !linked(bindingPath(i.pkg), i.symbol) {
			return fmt.Errorf("restart giode dev -vm to link %s.%s", i.pkg.Name(), i.specialization(nil))
		}
		return nil
	})
}

// Rewrite generic references in memory. Preserve call arguments,
// profiling directives and the cached original.
func (p *program) resolve(r *Resolver, files fstest.MapFS, add func(instance) error) error {
	p.native = r.native
	names := slices.Sorted(maps.Keys(p.packages))
	for _, name := range names {
		_, _ = p.Import(name)
	}
	var failures []error
	for _, name := range names {
		for _, tree := range p.packages[name] {
			if err := p.rewriteFile(files, name, tree, add); err != nil {
				failures = append(failures, err)
			}
		}
	}
	return errors.Join(failures...)
}

type edit struct {
	start, end token.Pos
	text       string
}

func (p *program) rewriteFile(files fstest.MapFS, pkg string, tree *ast.File, add func(instance) error) error {
	tf := p.fs.File(tree.Pos())
	src := *files[tf.Name()]
	var edits []edit
	var failures []error
	alias := "__giodeBuiltin"
	for bytes.Contains(src.Data, []byte(alias)) {
		alias += "_"
	}
	builtin := false
	ends := map[token.Pos]token.Pos{}
	var q types.Qualifier
	var selector *ast.SelectorExpr
	var skip, loopEnd token.Pos
	for n := range ast.Preorder(tree) {
		if n.Pos() < skip {
			continue
		}
		switch idx := n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			loopEnd = max(loopEnd, n.End())
		case *ast.GoStmt:
			// Yaegi restores a closure's slot when the goroutine finishes.
			// Launching the same literal in a loop can reuse the slot while
			// the previous goroutine is returning. Allocate it in a fresh frame.
			if _, ok := idx.Call.Fun.(*ast.FuncLit); ok && idx.Pos() < loopEnd {
				edits = append(edits, edit{idx.Pos(), idx.Pos(), "func(){ "}, edit{idx.End(), idx.End(), " }()"})
			}
		case *ast.CallExpr:
			if name := p.orderedCall(idx); name != "" {
				edits = append(edits, edit{idx.Fun.Pos(), idx.Fun.End(), alias + "." + name})
				builtin = true
			}
			edits = append(edits, p.wrapReceivers(pkg, tree, idx)...)
		case *ast.SelectorExpr:
			selector = idx
		case *ast.IndexExpr:
			ends[idx.X.End()] = idx.End()
		case *ast.IndexListExpr:
			ends[idx.X.End()] = idx.End()
		case *ast.Ident:
			inst, ok := p.info.Instances[idx]
			if !ok {
				continue
			}
			obj := p.info.Uses[idx]
			if obj == nil || obj.Pkg() == nil || p.packages[obj.Pkg().Path()] != nil {
				continue
			}
			_, isType := obj.(*types.TypeName)
			i := instance{pkg: obj.Pkg(), name: idx.Name, isType: isType, args: slices.Collect(inst.TypeArgs.Types())}
			skip = idx.End()
			if end, ok := ends[skip]; ok {
				skip = end
			}
			local := false
			key := i.specialization(func(t *types.Package) string {
				local = local || p.packages[t.Path()] != nil
				return t.Path()
			})
			start := idx.Pos()
			if selector != nil && selector.Sel == idx {
				start = selector.Pos()
			}
			if local {
				if q == nil {
					q = fileQualifier(pkg, tree, alias, &edits)
				}
				if code := p.interpreted(i, inst.Type, q, alias); code != "" {
					edits = append(edits, edit{start, skip, code})
					continue
				}
				if err := p.bindLocalTypes(&i, obj.Type()); err != nil {
					failures = append(failures, fmt.Errorf("%s: cannot bind %s.%s: %w", p.fs.Position(idx.Pos()), i.pkg.Name(), i.name, err))
					continue
				}
				key = i.specialization(func(t *types.Package) string { return t.Path() })
			}
			hash := sha256.Sum256([]byte(key))
			i.symbol = fmt.Sprintf("%s__%x", idx.Name, hash[:8])
			if err := add(i); err != nil {
				failures = append(failures, fmt.Errorf("%s: %w", p.fs.Position(idx.Pos()), err))
				continue
			}
			restoreType := local && returnsArgument(inst)
			code := i.symbol
			if bindingPath(i.pkg) == builtinPath {
				builtin = true
				code = alias + "." + code
			} else if restoreType {
				code = string(src.Data[tf.Offset(start):tf.Offset(idx.Pos())]) + code
			} else {
				start = idx.Pos()
			}
			if restoreType {
				code = typedCall(inst.Type.(*types.Signature), q, alias, code)
			}
			edits = append(edits, edit{start, skip, code})
		}
	}
	if len(failures) > 0 {
		return errors.Join(failures...)
	}
	if len(edits) == 0 {
		return nil
	}
	if builtin {
		at := tree.Name.End()
		edits = append(edits, edit{at, at, "; import " + alias + " \"giode.dev/builtin\""})
	}
	slices.SortStableFunc(edits, func(a, b edit) int { return cmp.Compare(a.start, b.start) })
	var out bytes.Buffer
	cursor := 0
	for _, e := range edits {
		out.Write(src.Data[cursor:tf.Offset(e.start)])
		out.WriteString(e.text)
		cursor = tf.Offset(e.end)
	}
	out.Write(src.Data[cursor:])
	src.Data = out.Bytes()
	files[tf.Name()] = &src
	return nil
}

// Keep the operations supported directly by the interpreter independent
// of the host's set of compiled types. All others use the native binding.
func (p *program) interpreted(i instance, t types.Type, q types.Qualifier, prefix string) string {
	if i.pkg.Path() == "slices" {
		if code := p.interpretedSlice(i, t, q, prefix); code != "" {
			return code
		}
	}
	p.needsLocalBindings = true
	if i.pkg.Path() == "sync" {
		return i.interpretedOnce(q, prefix)
	}
	return ""
}

func returnsArgument(inst types.Instance) bool {
	sig, ok := inst.Type.(*types.Signature)
	if !ok || sig.Results().Len() != 1 {
		return false
	}
	for t := range inst.TypeArgs.Types() {
		if types.Identical(sig.Results().At(0).Type(), t) {
			return true
		}
	}
	return false
}

// Yaegi can reuse the receiver slot of a native interface adapter on
// successive loop iterations. Give each appended value its own call frame
// so, for example, every TreeNode keeps its own Key and Children methods.
func (p *program) wrapReceivers(pkg string, tree *ast.File, call *ast.CallExpr) []edit {
	id, ok := call.Fun.(*ast.Ident)
	if !ok || p.info.Uses[id] != types.Universe.Lookup("append") || len(call.Args) < 2 || call.Ellipsis.IsValid() {
		return nil
	}
	slice, ok := p.info.TypeOf(call.Args[0]).(*types.Slice)
	if !ok {
		return nil
	}
	iface, ok := slice.Elem().Underlying().(*types.Interface)
	if !ok || iface.NumMethods() == 0 {
		return nil
	}
	var edits []edit
	for _, arg := range call.Args[1:] {
		t := p.info.TypeOf(arg)
		if t == nil {
			continue
		}
		concrete := t
		if ptr, ok := t.(*types.Pointer); ok {
			concrete = ptr.Elem()
		}
		named, ok := concrete.(*types.Named)
		if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != pkg || named.TypeArgs().Len() > 0 || types.IsInterface(t) {
			continue
		}
		available := true
		q := func(other *types.Package) string {
			if other.Path() == pkg {
				return ""
			}
			for _, imp := range tree.Imports {
				path, _ := strconv.Unquote(imp.Path.Value)
				if path == other.Path() {
					if imp.Name == nil {
						return other.Name()
					}
					return imp.Name.Name
				}
			}
			available = false
			return ""
		}
		wrapper := "func(v " + types.TypeString(t, q) + ") " + types.TypeString(slice.Elem(), q) + " { return v }("
		if available {
			edits = append(edits, edit{arg.Pos(), arg.Pos(), wrapper}, edit{arg.End(), arg.End(), ")"})
		}
	}
	return edits
}

func (p *program) orderedCall(call *ast.CallExpr) string {
	id, ok := call.Fun.(*ast.Ident)
	if !ok || (id.Name != "min" && id.Name != "max") || p.info.Uses[id] != types.Universe.Lookup(id.Name) {
		return ""
	}
	t := p.info.TypeOf(call)
	if t == nil {
		return ""
	}
	basic, ok := types.Unalias(types.Default(t)).(*types.Basic)
	if !ok || basic.Info()&types.IsOrdered == 0 {
		return ""
	}
	return strings.ToUpper(id.Name[:1]) + id.Name[1:] + types.Typ[basic.Kind()].Name()
}
