package gox

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

// Mask the view bodies without compiling them. This also makes declarations
// after a tag available to the language server while editing a .gox file.
func componentFile(fset *token.FileSet, path string, src []byte) *ast.File {
	g := newGen(path, src, nil, path)
	g.formatter = &sourceFormatter{prefix: "__gox_tag_", elements: make(map[string]*formatElement)}
	if code, _, err := g.goCode(0, false); err == nil {
		src = []byte(code)
	}
	f, _ := parser.ParseFile(fset, path, src, parser.SkipObjectResolution|parser.AllErrors)
	return f
}

func componentFiles(fset *token.FileSet, dir, pkg, skip, goos string) []*ast.File {
	var out []*ast.File
	files, _ := os.ReadDir(dir)
	for _, file := range files {
		name := file.Name()
		if strings.Contains(name, "_test.") && !strings.Contains(skip, "_test.") {
			continue
		}
		if !matchesPlatform(name, goos) || file.IsDir() || name == skip || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			continue
		}
		path := filepath.Join(dir, name)
		var f *ast.File
		switch filepath.Ext(name) {
		case ".go":
			f, _ = parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		case Ext:
			raw, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			f = componentFile(fset, path, raw)
		default:
			continue
		}
		if f != nil && f.Name != nil && f.Name.Name == pkg {
			out = append(out, f)
		}
	}
	return out
}

// A package containing only .gox files is invisible to go list until the
// overlay exists. Locate its sources relative to the module declaration.
func localViewPackage(dir, importPath string) (string, string) {
	if module.CheckImportPath(importPath) != nil {
		return "", ""
	}
	for {
		mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			prefix := modfile.ModulePath(mod)
			sub, ok := strings.CutPrefix(importPath, prefix+"/")
			if !ok && importPath != prefix {
				return "", ""
			}
			if importPath == prefix {
				sub = ""
			}
			pkgDir := filepath.Join(dir, filepath.FromSlash(sub))
			files, _ := os.ReadDir(pkgDir)
			for _, entry := range files {
				if entry.IsDir() || filepath.Ext(entry.Name()) != Ext || strings.HasSuffix(entry.Name(), "_test.gox") {
					continue
				}
				f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(pkgDir, entry.Name()), nil, parser.PackageClauseOnly)
				if err == nil {
					return pkgDir, f.Name.Name
				}
			}
			return "", ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ""
		}
		dir = parent
	}
}

// ComponentParameters lists the named props of a custom tag for editors.
// The current buffer can be incomplete, so use the parsed declarations even
// when the body containing the cursor has syntax errors.
func ComponentParameters(path string, src []byte, tag string, cursor int) []string {
	if path == "" || cursor < 0 || cursor > len(src) {
		return nil
	}
	g := newGen(path, src, nil, path)
	g.goos = PlatformFile(path)
	if head, _, qualified := strings.Cut(tag, "."); qualified && strings.EqualFold(head, g.catalogImports().giode) {
		return nil
	}
	// Close the tag being edited so the lexical probe can see bindings
	// such as Chip := design.Chip even before the user types the props.
	at := bytes.LastIndex(src[:cursor], []byte("<"+tag))
	if at < 0 {
		return nil
	}
	g.shadowed(at)
	if g.catalog.refs[at] == nil {
		end := at + 1 + len(tag)
		g = newGen(path, append(src[:end:end], '/', '>'), nil, path)
		g.shadowed(at)
	}
	g.components[at] = tag
	resolved, err := g.resolveComponents()
	if err != nil {
		return nil
	}
	sig := resolved[at].signature
	if sig == nil {
		return nil
	}
	var names []string
	if sig.argument != "" && sig.argument != "_" && sig.parameter(sig.argument) < 0 {
		names = append(names, sig.argument)
	}
	children := false
	for _, p := range sig.params {
		names = append(names, p.name)
		if p.kind == "Element" || p.kind == "string" || strings.EqualFold(p.name, "child") {
			children = true
		}
	}
	if children && sig.parameter("children") < 0 {
		names = append(names, "children")
	}
	return names
}

// Type check the masked view to resolve each call in its own lexical scope.
// Only read declarations for directly referenced packages. No build, export
// data or recursive loading of the app's dependency graph is required.
type componentTypes struct {
	goos    string
	fset    *token.FileSet
	imports map[string]*types.Package
	aliases map[*types.Package]string
	fields  map[token.Pos]ast.Expr
}

func (ct *componentTypes) Import(path string) (*types.Package, error) {
	if pkg := ct.imports[path]; pkg != nil {
		return pkg, nil
	}
	return nil, fmt.Errorf("no component declarations for %s", path)
}

func (ct *componentTypes) check(path string, files []*ast.File, declarationsOnly bool) *types.Package {
	// Keep syntax for parameters whose dependencies are outside the packages
	// scanned here, e.g. ui.Element in a component using an aliased import.
	for _, file := range files {
		ast.Inspect(file, func(node ast.Node) bool {
			if field, ok := node.(*ast.Field); ok {
				for _, name := range field.Names {
					ct.fields[name.Pos()] = field.Type
				}
			}
			return true
		})
	}
	conf := types.Config{
		Importer:                 ct,
		IgnoreFuncBodies:         declarationsOnly,
		DisableUnusedImportCheck: true,
		// The probe calls are placeholders. The final Go build checks errors.
		Error: func(error) {},
	}
	pkg, _ := conf.Check(path, ct.fset, files, nil)
	return pkg
}

func (ct *componentTypes) loadImports(dir string, f *ast.File, wanted map[string]bool) {
	paths := make(map[string]*ast.ImportSpec)
	args := []string{"list", "-e", "-find", "-json=ImportPath,Name,Dir", "--"}
	for _, spec := range f.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if path == giodePath || spec.Name != nil && spec.Name.Name == "_" {
			continue
		}
		paths[path] = spec
		args = append(args, path)
	}
	if len(paths) == 0 {
		return
	}
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	if ct.goos != "" {
		cmd.Env = append(os.Environ(), "GOOS="+ct.goos)
		if ct.goos == "js" {
			cmd.Env = append(cmd.Env, "GOARCH=wasm")
		}
	}
	data, _ := cmd.Output()
	dec := json.NewDecoder(bytes.NewReader(data))
	for dec.More() {
		var meta struct{ ImportPath, Name, Dir string }
		if dec.Decode(&meta) != nil {
			break
		}
		spec := paths[meta.ImportPath]
		if spec == nil {
			continue
		}
		if meta.Name == "" {
			meta.Dir, meta.Name = localViewPackage(dir, meta.ImportPath)
		}
		alias := meta.Name
		if spec.Name != nil {
			alias = spec.Name.Name
		}
		if meta.Dir == "" || !wanted[strings.ToLower(alias)] {
			continue
		}
		files := componentFiles(ct.fset, meta.Dir, meta.Name, "", ct.goos)
		if len(files) > 0 {
			pkg := ct.check(meta.ImportPath, files, true)
			ct.imports[meta.ImportPath] = pkg
			ct.aliases[pkg] = alias
		}
	}
}

func (g *gen) resolveComponents() (map[int]component, error) {
	scope := g.catalogImports()
	if scope.file == nil {
		return nil, nil
	}
	ct := &componentTypes{
		goos:    g.goos,
		fset:    scope.fset,
		imports: make(map[string]*types.Package),
		aliases: make(map[*types.Package]string),
		fields:  make(map[token.Pos]ast.Expr),
	}
	// These types occur in view signatures and generated literals. Model
	// their names without loading the full framework and graphics stack.
	framework := types.NewPackage(giodePath, "giode")
	for _, name := range []string{"Element", "Styles"} {
		obj := types.NewTypeName(token.NoPos, framework, name, nil)
		types.NewNamed(obj, types.NewInterfaceType(nil, nil).Complete(), nil)
		framework.Scope().Insert(obj)
	}
	framework.MarkComplete()
	ct.imports[giodePath] = framework
	ct.aliases[framework] = giodeName
	dir := filepath.Dir(g.path)
	files := componentFiles(ct.fset, dir, scope.pkg, filepath.Base(g.path), g.goos)
	files = append(files, scope.file)
	// Follow bindings, not unrelated imports used elsewhere in view bodies.
	wanted := make(map[string]bool)
	seen := make(map[ast.Node]bool)
	var visit func(ast.Node) bool
	visit = func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.BlockStmt:
			return false
		case *ast.SelectorExpr:
			if ident, ok := n.X.(*ast.Ident); ok && ident.Obj == nil {
				wanted[strings.ToLower(ident.Name)] = true
			}
		case *ast.Ident:
			if n.Obj != nil {
				if decl, ok := n.Obj.Decl.(ast.Node); ok && !seen[decl] {
					seen[decl] = true
					ast.Inspect(decl, visit)
				}
			}
		}
		return true
	}
	for at, tag := range g.components {
		if ref := scope.refs[at]; ref != nil {
			visit(ref)
			if head, _, ok := strings.Cut(tag, "."); ok && ref.Obj == nil {
				wanted[strings.ToLower(head)] = true
			}
		}
	}
	delete(wanted, strings.ToLower(scope.giode))
	if len(wanted) != 0 {
		ct.loadImports(dir, scope.file, wanted)
	}
	pkg := ct.check(scope.pkg, files, false)
	resolved := make(map[int]component)
	for at, tag := range g.components {
		ref := scope.refs[at]
		if ref == nil {
			continue
		}
		c, err := ct.component(pkg, ref.Pos(), tag)
		if err != nil {
			return nil, g.errorf(at+1, "%v", err)
		}
		if c.name != "" && (c.name != tag || c.signature != nil || c.methods.Result != "") {
			resolved[at] = c
		}
	}
	return resolved, nil
}

// Preserve exact Go spellings. A folded lookup must have one unique match.
func lookupName(names []string, name string) (string, error) {
	if slices.Contains(names, name) {
		return name, nil
	}
	match := ""
	for _, n := range names {
		if strings.EqualFold(name, n) {
			if match != "" {
				return "", fmt.Errorf("ambiguous component <%s>: use the Go spelling", name)
			}
			match = n
		}
	}
	return match, nil
}

func (ct *componentTypes) component(pkg *types.Package, pos token.Pos, tag string) (component, error) {
	parts := strings.Split(tag, ".")
	scope := pkg.Scope().Innermost(pos)
	if scope == nil {
		scope = pkg.Scope()
	}
	_, obj := scope.LookupParent(parts[0], pos)
	if obj == nil {
		for s := scope; s != nil && s != types.Universe; s = s.Parent() {
			name, err := lookupName(s.Names(), parts[0])
			if err != nil {
				return component{}, err
			}
			if name != "" {
				_, obj = s.LookupParent(name, pos)
				if obj != nil {
					break
				}
			}
		}
	}
	if obj == nil {
		return component{}, nil
	}
	parts[0] = obj.Name()
	for i := 1; i < len(parts); i++ {
		if p, ok := obj.(*types.PkgName); ok {
			s := p.Imported().Scope()
			name, err := lookupName(s.Names(), parts[i])
			if err != nil {
				return component{}, err
			}
			obj = s.Lookup(name)
		} else {
			var err error
			obj, err = componentMember(obj.Type(), pkg, parts[i])
			if err != nil {
				return component{}, err
			}
		}
		if obj == nil {
			return component{}, nil
		}
		parts[i] = obj.Name()
	}
	c := component{name: strings.Join(parts, ".")}
	if fn, ok := obj.Type().Underlying().(*types.Signature); ok {
		c.signature = ct.signature(fn)
		if fn.Results().Len() == 1 {
			result := fn.Results().At(0).Type()
			for sel := range types.NewMethodSet(result).Methods() {
				method := sel.Obj()
				if !method.Exported() {
					continue
				}
				c.methods.Result = types.TypeString(result, ct.qualifier)
				// An embedded setter may return the inner control. Keep the
				// component as the result of the tag in that case, too.
				results := method.Type().(*types.Signature).Results()
				if results.Len() != 1 || !types.Identical(results.At(0).Type(), result) {
					c.methods.Void = append(c.methods.Void, method.Name())
				} else {
					c.methods.Fluent = append(c.methods.Fluent, method.Name())
				}
			}
		}
	}
	return c, nil
}

// Ask Go to resolve promotion, visibility and pointer receivers. For a
// different capitalization, retry with the spelling from the declaration.
func componentMember(typ types.Type, pkg *types.Package, name string) (types.Object, error) {
	if obj, _, _ := types.LookupFieldOrMethod(typ, true, pkg, name); obj != nil {
		return obj, nil
	}
	var names []string
	base := typ
	if ptr, ok := typ.(*types.Pointer); ok {
		base = ptr.Elem()
	} else if !types.IsInterface(typ) {
		typ = types.NewPointer(typ)
	}
	if st, ok := base.Underlying().(*types.Struct); ok {
		for field := range st.Fields() {
			names = append(names, field.Name())
		}
	}
	for method := range types.NewMethodSet(typ).Methods() {
		names = append(names, method.Obj().Name())
	}
	actual, err := lookupName(names, name)
	if err != nil || actual == "" {
		return nil, err
	}
	obj, _, _ := types.LookupFieldOrMethod(typ, true, pkg, actual)
	return obj, nil
}
