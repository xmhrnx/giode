package devtools

import (
	"fmt"
	"go/ast"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing/fstest"

	"golang.org/x/mod/module"
)

type embedSpec struct {
	name, kind string
	patterns   []string
	files      fstest.MapFS
}

func parseEmbeds(tree *ast.File) ([]embedSpec, error) {
	alias := ""
	for _, imp := range tree.Imports {
		if name, _ := strconv.Unquote(imp.Path.Value); name == "embed" {
			alias = "embed"
			if imp.Name != nil {
				alias = imp.Name.Name
			}
		}
	}
	var specs []embedSpec
	for _, decl := range tree.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.VAR {
			continue
		}
		shared, err := embedPatterns(group.Doc)
		if err != nil {
			return nil, err
		}
		if len(shared) > 0 && len(group.Specs) != 1 {
			return nil, fmt.Errorf("//go:embed requires a single variable")
		}
		for _, item := range group.Specs {
			v := item.(*ast.ValueSpec)
			patterns, err := embedPatterns(v.Doc)
			if err != nil {
				return nil, err
			}
			patterns = append(patterns, shared...)
			if len(patterns) == 0 {
				continue
			}
			if alias == "" {
				return nil, fmt.Errorf("//go:embed requires importing \"embed\"")
			}
			if len(v.Names) != 1 || v.Names[0].Name == "_" || v.Type == nil || len(v.Values) != 0 {
				return nil, fmt.Errorf("//go:embed requires one typed variable without an initializer")
			}
			spec := embedSpec{name: v.Names[0].Name, patterns: patterns}
			switch t := ast.Unparen(v.Type).(type) {
			case *ast.Ident:
				switch {
				case t.Name == "string":
					spec.kind = "string"
				case alias == "." && t.Name == "FS":
					spec.kind = "embed.FS"
				}
			case *ast.ArrayType:
				if el, ok := t.Elt.(*ast.Ident); ok && t.Len == nil && el.Name == "byte" {
					spec.kind = "[]byte"
				}
			case *ast.SelectorExpr:
				if x, ok := t.X.(*ast.Ident); ok && x.Name == alias && t.Sel.Name == "FS" {
					spec.kind = "embed.FS"
				}
			}
			if spec.kind == "" {
				return nil, fmt.Errorf("//go:embed %s: expected string, []byte or embed.FS", spec.name)
			}
			specs = append(specs, spec)
		}
	}
	return specs, nil
}

func embedPatterns(doc *ast.CommentGroup) ([]string, error) {
	if doc == nil {
		return nil, nil
	}
	var patterns []string
	for _, c := range doc.List {
		d, ok := ast.ParseDirective(c.Pos(), c.Text)
		if !ok || d.Tool != "go" || d.Name != "embed" {
			continue
		}
		args, err := d.ParseArgs()
		if err != nil {
			return nil, fmt.Errorf("//go:embed: %w", err)
		}
		if len(args) == 0 {
			return nil, fmt.Errorf("//go:embed requires a pattern")
		}
		for _, arg := range args {
			glob := strings.TrimPrefix(arg.Arg, "all:")
			if _, err := path.Match(glob, ""); err != nil || glob == "." || !fs.ValidPath(glob) {
				return nil, fmt.Errorf("//go:embed: invalid pattern %q", arg.Arg)
			}
			patterns = append(patterns, arg.Arg)
		}
	}
	return patterns, nil
}

// Re-evaluate patterns even when the declaring source file hasn't changed.
// Reuse file contents until the file changes. Never mutate a live snapshot.
func (f *sourceFile) refreshEmbeds(dir string) (*sourceFile, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	next := f
	for i, spec := range f.embeds {
		files := fstest.MapFS{}
		for _, pattern := range spec.patterns {
			if err := spec.collect(root.FS(), pattern, files); err != nil {
				return nil, fmt.Errorf("//go:embed %s: %w", pattern, err)
			}
		}
		if spec.kind != "embed.FS" && len(files) != 1 {
			return nil, fmt.Errorf("//go:embed %s: %s requires exactly one file", spec.name, spec.kind)
		}
		if maps.Equal(files, spec.files) {
			continue
		}
		if next == f {
			clone := *f
			clone.embeds = slices.Clone(f.embeds)
			next = &clone
		}
		next.embeds[i].files = files
	}
	return next, nil
}

func (s embedSpec) value() any {
	if s.kind == "embed.FS" {
		// The source modification times belong to the watcher. Like embed.FS,
		// the public file metadata has no timestamps.
		files := make(fstest.MapFS, len(s.files))
		for name, file := range s.files {
			files[name] = &fstest.MapFile{Data: file.Data, Mode: 0444}
		}
		return EmbeddedFS{files: &files}
	}
	for _, file := range s.files {
		if s.kind == "string" {
			return string(file.Data)
		}
		return slices.Clone(file.Data)
	}
	panic("missing embedded file")
}

func badEmbedName(name string) bool {
	switch name {
	case ".git", ".hg", ".svn", ".bzr":
		return true
	}
	return module.CheckFilePath(name) != nil
}

func (s embedSpec) collect(root fs.FS, pattern string, files fstest.MapFS) error {
	glob, all := strings.CutPrefix(pattern, "all:")
	matches, err := fs.Glob(root, glob)
	if err != nil {
		return err
	}
	if len(matches) == 0 {
		return fmt.Errorf("no matching files found")
	}
	checked := map[string]bool{}
	for _, match := range matches {
		// A wildcard can match through an intermediate symlink or module.
		for dir := path.Dir(match); dir != "." && !checked[dir]; dir = path.Dir(dir) {
			info, err := fs.Lstat(root, dir)
			if err != nil {
				return err
			}
			if !info.IsDir() || badEmbedName(info.Name()) || moduleDir(root, dir) {
				return fmt.Errorf("cannot embed %s through %s", match, dir)
			}
			checked[dir] = true
		}
		info, err := fs.Lstat(root, match)
		if err != nil {
			return err
		}
		if badEmbedName(info.Name()) {
			return fmt.Errorf("cannot embed %s: invalid name", match)
		}
		if info.Mode().IsRegular() {
			if err := s.addFile(root, files, match, info); err != nil {
				return err
			}
			continue
		}
		if !info.IsDir() {
			return fmt.Errorf("cannot embed irregular file %s", match)
		}
		found := false
		err = fs.WalkDir(root, match, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			base := d.Name()
			hidden := strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_")
			if name != match && hidden && !all {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if badEmbedName(base) || (d.IsDir() && moduleDir(root, name)) {
				if name != match && d.IsDir() {
					return fs.SkipDir
				}
				return fmt.Errorf("cannot embed %s", name)
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			found = true
			if files[name] != nil {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			return s.addFile(root, files, name, info)
		})
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("cannot embed directory %s: contains no embeddable files", match)
		}
	}
	return nil
}

func moduleDir(root fs.FS, dir string) bool {
	_, err := fs.Lstat(root, path.Join(dir, "go.mod"))
	return err == nil
}

func (s embedSpec) addFile(root fs.FS, files fstest.MapFS, name string, info fs.FileInfo) error {
	if old := s.files[name]; old != nil && info.Size() == int64(len(old.Data)) && info.ModTime().Equal(old.ModTime) {
		files[name] = old
		return nil
	}
	data, err := fs.ReadFile(root, name)
	if err != nil {
		return err
	}
	files[name] = &fstest.MapFile{Data: data, ModTime: info.ModTime()}
	return nil
}
