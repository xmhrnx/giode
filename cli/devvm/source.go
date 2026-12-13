package devvm

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing/fstest"
	"time"

	"github.com/xmhrnx/giode/v2/cli/internal/devtools"
	"github.com/xmhrnx/giode/v2/cli/internal/gox"
	"golang.org/x/mod/modfile"
)

type source struct {
	root, module, entry string
	build               build.Context
	cache               map[string]*sourceFile
}

type sourceFile struct {
	modified time.Time
	size     int64
	code     *fstest.MapFile
	imports  []string
}

func newSource(dir string, tags []string) (*source, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for root := dir; ; root = filepath.Dir(root) {
		mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
		if err == nil {
			rel, err := filepath.Rel(root, dir)
			if err != nil {
				return nil, err
			}
			module := modfile.ModulePath(mod)
			if module == "" {
				return nil, fmt.Errorf("missing module path in %s/go.mod", root)
			}
			ctx := build.Default
			ctx.BuildTags = tags
			return &source{root: root, module: module, entry: path.Join(module, filepath.ToSlash(rel)), build: ctx}, nil
		}
		if !os.IsNotExist(err) || root == filepath.Dir(root) {
			return nil, err
		}
	}
}

const pollInterval = 75 * time.Millisecond

func (s *source) wait() fstest.MapFS {
	var last string
	if s.cache != nil {
		time.Sleep(pollInterval)
	}
	for {
		files, err := s.scan()
		if err == nil && files != nil {
			return files
		}
		if err != nil && last != err.Error() {
			fmt.Fprintln(os.Stderr, "giode dev -vm:", err)
			last = err.Error()
		}
		time.Sleep(pollInterval)
	}
}

// Follow only imports inside this module. Unchanged translated files are
// shared between snapshots. Deleted files and unreachable packages fall out.
func (s *source) scan() (fstest.MapFS, error) {
	seen := map[string]bool{}
	queue := []string{s.entry}
	next := map[string]*sourceFile{}
	for len(queue) > 0 {
		pkg := queue[0]
		queue = queue[1:]
		if seen[pkg] {
			continue
		}
		seen[pkg] = true
		rel := strings.TrimPrefix(strings.TrimPrefix(pkg, s.module), "/")
		dir := filepath.Join(s.root, filepath.FromSlash(rel))
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			virtual := sourceName(e)
			if virtual == "" {
				continue
			}
			info, err := e.Info()
			if err != nil {
				return nil, err
			}
			file := filepath.Join(dir, e.Name())
			key := path.Join("src", pkg, virtual)
			if _, used := next[key]; used {
				return nil, fmt.Errorf("duplicate VM source %s", key)
			}
			f := s.cache[key]
			if f == nil || !f.modified.Equal(info.ModTime()) || f.size != info.Size() {
				f, err = s.translate(file, virtual)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", file, err)
				}
				f.modified, f.size = info.ModTime(), info.Size()
			}
			next[key] = f
			queue = append(queue, f.imports...)
		}
	}
	if maps.Equal(next, s.cache) && s.cache != nil {
		return nil, nil
	}
	s.cache = next
	files := fstest.MapFS{}
	for name, f := range next {
		if f.code != nil {
			files[name] = f.code
		}
	}
	return files, nil
}

func sourceName(e os.DirEntry) string {
	name := e.Name()
	if !e.Type().IsRegular() || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return ""
	}
	if filepath.Ext(name) == gox.Ext {
		name = gox.OutputName(name)
	}
	if filepath.Ext(name) != ".go" || strings.HasSuffix(name, "_test.go") {
		return ""
	}
	return name
}

func (s *source) translate(file, virtual string) (*sourceFile, error) {
	src, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	ctx := s.build
	ctx.OpenFile = func(string) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(src)), nil }
	match, err := ctx.MatchFile(filepath.Dir(file), virtual)
	if err != nil || !match {
		return &sourceFile{}, err
	}
	if filepath.Ext(file) == gox.Ext {
		src, err = gox.Generate(file, src, nil)
		if err != nil {
			return nil, err
		}
	}
	fs := token.NewFileSet()
	tree, err := parser.ParseFile(fs, file, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	f := &sourceFile{imports: []string{}}
	for _, spec := range tree.Imports {
		p, _ := strconv.Unquote(spec.Path.Value)
		if p == s.module || strings.HasPrefix(p, s.module+"/") {
			if !filepath.IsLocal(filepath.FromSlash(p)) || path.Clean(p) != p {
				return nil, fmt.Errorf("invalid import %q", p)
			}
			f.imports = append(f.imports, p)
		}
	}
	for n := range ast.Preorder(tree) {
		if _, ok := n.(*ast.GoStmt); ok {
			return nil, fmt.Errorf("%s: goroutines require native giode dev", fs.Position(n.Pos()))
		}
	}
	src, err = embedFiles(file, src, fs, tree)
	if err != nil {
		return nil, err
	}
	code, err := devtools.Instrument(s.root, file, tree.Name.Name, src)
	if err != nil {
		return nil, err
	}
	if code == nil {
		code = src
	}
	f.code = &fstest.MapFile{Data: code}
	return f, nil
}

// Support the starter's single-file //go:embed declarations in memory.
func embedFiles(file string, src []byte, fs *token.FileSet, tree *ast.File) ([]byte, error) {
	for _, decl := range slices.Backward(tree.Decls) {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Doc == nil || d.Tok != token.VAR {
			continue
		}
		for _, c := range d.Doc.List {
			arg, ok := strings.CutPrefix(c.Text, "//go:embed ")
			if !ok {
				continue
			}
			if len(d.Specs) != 1 || !filepath.IsLocal(arg) {
				return nil, fmt.Errorf("unsupported embed directive %s", c.Text)
			}
			spec := d.Specs[0].(*ast.ValueSpec)
			if len(spec.Names) != 1 || spec.Type == nil || len(spec.Values) != 0 {
				return nil, fmt.Errorf("unsupported embed directive %s", c.Text)
			}
			offset := func(pos token.Pos) int { return fs.PositionFor(pos, false).Offset }
			typ := string(src[offset(spec.Type.Pos()):offset(spec.Type.End())])
			if typ != "string" && typ != "[]byte" {
				return nil, fmt.Errorf("embed %s requires native giode dev", typ)
			}
			data, err := os.ReadFile(filepath.Join(filepath.Dir(file), arg))
			if err != nil {
				return nil, err
			}
			end := offset(spec.End())
			src = slices.Insert(src, end, []byte(" = "+typ+"("+strconv.Quote(string(data))+")")...)
		}
	}
	return src, nil
}
