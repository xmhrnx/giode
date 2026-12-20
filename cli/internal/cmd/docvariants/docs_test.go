package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/xmhrnx/giode/v2/cli/internal/gox"
)

// Check both authored examples and the alternatives generated for the site.
// Snippets may refer to surrounding app state, so check translation without
// asking the Go linker to resolve the rest of the example app.
func TestWebsiteGOX(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join("..", "..", "..", "..", "docs")
	fence := regexp.MustCompile("(?m)^```(gox|go)\\b([^\\n]*)\\n([\\s\\S]*?)^```")
	count := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range fence.FindAllStringSubmatch(string(data), -1) {
			src := m[3]
			if m[1] == "go" {
				if strings.Contains(m[2], "tab=") {
					continue
				}
				src = toGOX(src)
				if src == m[3] {
					continue
				}
			}
			count++
			checkExample(t, filepath.Join(dir, "example.gox"), path, src)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("no GOX examples found")
	}
	t.Logf("translated %d GOX examples", count)
}

func checkExample(t *testing.T, name, path, src string) {
	t.Helper()
	const pkg = "package example\n"
	if strings.HasPrefix(src, "package ") {
		if _, err := gox.Generate(name, []byte(src), nil); err != nil {
			t.Errorf("%s: %v", path, err)
		}
		return
	}
	if _, err := gox.Generate(name, []byte(pkg+src), nil); err == nil {
		return // Top-level declarations.
	}
	// A statement example may start with a separate import block.
	var imports string
	if strings.HasPrefix(src, "import ") {
		imports, src, _ = strings.Cut(src, "\n\n")
	}
	wrapped := pkg + imports + "\nfunc example() {\n" + src + "\n}"
	if _, err := gox.Generate(name, []byte(wrapped), nil); err != nil {
		t.Errorf("%s: %v\n%s", path, err, src)
	}
}
