// Package heapview attributes Go heap samples to application source.
package heapview

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

//go:embed _hook/capture.go
var hook string

const counterPackage = "github.com/xmhrnx/giode/v2/devtools/memory"

// Extend adds a single init function to the virtual main package. The
// collector uses only the standard library unless the app already imports
// the optional counters. Older Giode projects need no framework upgrade.
func Extend(ctx context.Context, dir, target, manifest string, flags []string) error {
	args := append([]string{"list", "-json=Name,Dir,Deps"}, flags...)
	cmd := exec.CommandContext(ctx, "go", append(args, target)...)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("list app: %w", err)
	}
	var pkg struct {
		Name, Dir string
		Deps      []string
	}
	if err = json.Unmarshal(data, &pkg); err != nil {
		return err
	}
	if pkg.Name != "main" || pkg.Dir == "" {
		return errors.New("expected one main package")
	}
	source := hook
	if slices.Contains(pkg.Deps, counterPackage) {
		source = strings.NewReplacer("// giode:memory-import", `giodeCounters "`+counterPackage+`"`,
			"// giode:memory-snapshot", `meta["Variables"] = giodeCounters.Snapshot()`).Replace(source)
	}
	data, err = os.ReadFile(manifest)
	if err != nil {
		return err
	}
	var overlay struct{ Replace map[string]string }
	if err = json.Unmarshal(data, &overlay); err != nil {
		return err
	}
	virtual := filepath.Join(pkg.Dir, "giode_heap_capture.go")
	for {
		_, reserved := overlay.Replace[virtual]
		_, err = os.Lstat(virtual)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if !reserved && os.IsNotExist(err) {
			break
		}
		virtual = filepath.Join(pkg.Dir, "giode_"+filepath.Base(virtual))
	}
	file, err := os.CreateTemp(filepath.Dir(manifest), "memory-*.go")
	if err != nil {
		return err
	}
	_, err = file.WriteString(source)
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	overlay.Replace[virtual] = file.Name()
	data, err = json.Marshal(overlay)
	if err != nil {
		return err
	}
	return os.WriteFile(manifest, data, 0600)
}
