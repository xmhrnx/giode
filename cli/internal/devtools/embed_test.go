package devtools

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func embedProject(t *testing.T) (string, *Source) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{
		"go.mod", "data/value.txt", "data/.private", "data/_internal/file",
		"data/other/go.mod", "data/other/ignored", "data/.git/config", "data/sub/file", "two words",
	} {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("module example.org/demo\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	src, err := NewSource(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	return dir, src
}

func TestEmbedPatterns(t *testing.T) {
	dir, src := embedProject(t)
	code := `package main
import "embed"

//go:embed data data/*.txt "two words"
var normal embed.FS

//go:embed all:data
var allFiles embed.FS

//go:embed data/.private
var explicit embed.FS
`
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(code), 0644); err != nil {
		t.Fatal(err)
	}
	snapshot, err := src.Scan()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"normal":   {"data/value.txt", "data/sub/file", "two words"},
		"allFiles": {"data/value.txt", "data/sub/file", "data/.private", "data/_internal/file"},
		"explicit": {"data/.private"},
	}
	specs := snapshot.embeds["src/example.org/demo/main.go"]
	if len(specs) != len(want) {
		t.Fatalf("found %d directives", len(specs))
	}
	for _, spec := range specs {
		files := spec.value().(EmbeddedFS)
		if err := fstest.TestFS(files, want[spec.name]...); err != nil {
			t.Errorf("%s: %v", spec.name, err)
		}
		if len(spec.files) != len(want[spec.name]) {
			t.Fatalf("unexpected files for %s: %v", spec.name, spec.files)
		}
		info, err := fs.Stat(files, want[spec.name][0])
		if err != nil || !info.ModTime().IsZero() || info.Mode() != 0444 {
			t.Fatalf("metadata: %v %v", info, err)
		}
	}
}

func TestInvalidEmbedPatterns(t *testing.T) {
	for _, pattern := range []string{
		".", "../outside", "/absolute", "data//value.txt", "data/[", "empty",
		"missing*", "data/other/ignored", "data/.git/config", `"unterminated`,
	} {
		t.Run(pattern, func(t *testing.T) {
			dir, src := embedProject(t)
			if err := os.Mkdir(filepath.Join(dir, "empty"), 0755); err != nil {
				t.Fatal(err)
			}
			checkInvalidEmbed(t, dir, src, pattern, "embed.FS")
		})
	}
	dir, src := embedProject(t)
	checkInvalidEmbed(t, dir, src, "data", "[]byte")
	checkInvalidEmbed(t, dir, src, "data", "string")
}

func TestEmbedRejectsSymlinks(t *testing.T) {
	dir, src := embedProject(t)
	if err := os.Symlink("data", filepath.Join(dir, "link")); err != nil {
		t.Skip(err)
	}
	checkInvalidEmbed(t, dir, src, "link", "embed.FS")
	checkInvalidEmbed(t, dir, src, "link/*.txt", "embed.FS")
}

func checkInvalidEmbed(t *testing.T, dir string, src *Source, pattern, kind string) {
	t.Helper()
	code := "package main\nimport \"embed\"\n//go:embed " + pattern + "\nvar files " + kind + "\n"
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(code), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := src.Scan(); err == nil || !strings.Contains(err.Error(), "//go:embed") {
		t.Errorf("expected a directive error for %q, got %v", pattern, err)
	}
}
