package gox

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

// Keep Go identifiers intact. Only identifiers used as tags are looked up
// without case, after parsing the translated file so imports and declarations
// following JSX are visible.

type identifiers map[string]ast.Expr

func (ids identifiers) lookup(tag string) (string, error) {
	if _, ok := ids[tag]; ok {
		return tag, nil
	}
	found := ""
	for name := range ids {
		if strings.EqualFold(name, tag) {
			if found != "" {
				return "", fmt.Errorf("ambiguous component <%s>: use the Go spelling", tag)
			}
			found = name
		}
	}
	if found == "" {
		// Leave undefined names for the Go compiler to diagnose.
		return tag, nil
	}
	return found, nil
}

func (ids identifiers) addFile(f *ast.File) {
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil {
				ids[d.Name.Name] = d.Type
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.ValueSpec:
					for i, n := range s.Names {
						ids[n.Name] = s.Type
						if i < len(s.Values) {
							if fn, ok := s.Values[i].(*ast.FuncLit); ok {
								ids[n.Name] = fn.Type
							}
						}
					}
				case *ast.TypeSpec:
					ids[s.Name.Name] = s.Type
				}
			}
		}
	}
}

// Mask the view bodies without compiling them. This also makes declarations
// after a tag available to the language server while editing a .gox file.
func componentFile(path string, src []byte) *ast.File {
	g := newGen(path, src, nil, path)
	g.formatter = &sourceFormatter{prefix: "__gox_tag_", elements: make(map[string]*formatElement)}
	if code, _, err := g.goCode(0, false); err == nil {
		src = []byte(code)
	}
	f, _ := parser.ParseFile(token.NewFileSet(), path, src, parser.SkipObjectResolution|parser.AllErrors)
	return f
}

func packageIdentifiers(dir, pkg, skip string) identifiers {
	ids := identifiers{}
	files, _ := os.ReadDir(dir)
	for _, file := range files {
		name := file.Name()
		if strings.Contains(name, "_test.") && !strings.Contains(skip, "_test.") {
			continue
		}
		if file.IsDir() || name == skip || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			continue
		}
		path := filepath.Join(dir, name)
		var f *ast.File
		switch filepath.Ext(name) {
		case ".go":
			f, _ = parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		case Ext:
			raw, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			f = componentFile(path, raw)
		default:
			continue
		}
		if f != nil && f.Name != nil && f.Name.Name == pkg {
			ids.addFile(f)
		}
	}
	return ids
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

func (g *gen) resolveComponents(translated []byte) (map[string]component, error) {
	f, err := parser.ParseFile(token.NewFileSet(), g.path, translated, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	return g.resolveFile(f)
}

func (g *gen) resolveFile(f *ast.File) (map[string]component, error) {
	path, refs := g.path, g.components
	dir := filepath.Dir(path)
	local := packageIdentifiers(dir, f.Name.Name, filepath.Base(path))
	local.addFile(f)
	aliases := identifiers{}
	imported := map[string]identifiers{}
	needImports := false
	for ref := range refs {
		if strings.Contains(ref, ".") {
			needImports = true
			break
		}
	}
	if needImports {
		// go list supplies the declared package name even for versioned imports.
		imports := map[string]*ast.ImportSpec{}
		args := []string{"list", "-e", "-find", "-json=ImportPath,Name,Dir", "--"}
		for _, i := range f.Imports {
			if i.Name != nil && (i.Name.Name == "_" || i.Name.Name == "." || i.Name.Name == giodeName || i.Name.Name == fmtName || i.Name.Name == propsName) {
				continue
			}
			p, _ := strconv.Unquote(i.Path.Value)
			args = append(args, p)
			imports[p] = i
		}
		if len(imports) > 0 {
			cmd := exec.Command("go", args...)
			cmd.Dir = dir
			data, _ := cmd.Output()
			dec := json.NewDecoder(bytes.NewReader(data))
			for dec.More() {
				var pkg struct{ ImportPath, Name, Dir string }
				if dec.Decode(&pkg) != nil {
					break
				}
				i := imports[pkg.ImportPath]
				if pkg.Name == "" {
					pkg.Dir, pkg.Name = localViewPackage(dir, pkg.ImportPath)
				}
				if i == nil || pkg.Dir == "" {
					continue
				}
				alias := pkg.Name
				if i.Name != nil {
					alias = i.Name.Name
				}
				for ref := range refs {
					prefix, _, ok := strings.Cut(ref, ".")
					if ok && strings.EqualFold(prefix, alias) {
						aliases[alias] = nil
						imported[alias] = packageIdentifiers(pkg.Dir, pkg.Name, "")
						break
					}
				}
			}
		}
	}
	resolved := map[string]component{}
	for tag, offset := range refs {
		var c component
		var err error
		if prefix, member, ok := strings.Cut(tag, "."); ok {
			alias, e := aliases.lookup(prefix)
			err = e
			if err == nil {
				head, rest, qualified := strings.Cut(member, ".")
				var actual string
				actual, err = imported[alias].lookup(head)
				c.name = alias + "." + actual
				if qualified {
					c.name += "." + rest
				} else {
					c.signature = imported[alias].signature(actual, alias+".")
				}
			}
		} else {
			c.name, err = local.lookup(tag)
			c.signature = local.signature(c.name, "")
		}
		if err != nil {
			return nil, g.errorf(offset, "%v", err)
		}
		if c.name != tag || c.signature != nil {
			resolved[tag] = c
		}
	}
	return resolved, nil
}

// ComponentParameters lists the named props of a custom tag for editors.
// The current buffer can be incomplete, so use the parsed declarations even
// when the body containing the cursor has syntax errors.
func ComponentParameters(path string, src []byte, tag string, cursor int) []string {
	if path == "" || intrinsics[strings.ToLower(tag)].fn != "" {
		return nil
	}
	f := componentFile(path, src)
	if f == nil || f.Name == nil || f.Name.Name == "" {
		return nil
	}
	g := newGen(path, src, nil, path)
	if head, _, qualified := strings.Cut(tag, "."); qualified && strings.EqualFold(head, g.catalogImports().giode) {
		return nil
	}
	// Close the tag being edited so the lexical probe can see bindings
	// such as Chip := design.Chip even before the user types the props.
	at := bytes.LastIndex(src[:cursor], []byte("<"+tag))
	if at < 0 {
		return nil
	}
	end := at + 1 + len(tag)
	g.src = append(src[:end:end], '/', '>')
	n := &node{tag: tag, at: at}
	sig := g.componentSignature(n)
	if len(g.components) != 0 {
		var err error
		g.resolved, err = g.resolveFile(f)
		if err != nil {
			return nil
		}
		sig = g.componentSignature(n)
	}
	if sig == nil {
		return nil
	}
	var names []string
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
