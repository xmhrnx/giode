package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2/cli/internal/config"
	"github.com/xmhrnx/giode/v2/cli/internal/giopatch"
	"github.com/xmhrnx/giode/v2/cli/internal/progress"
)

// gioBuild is how a build uses Gio: the go.mod of the patched copy
// (-modfile; empty when not patched), the build tags, and a cleanup.
type gioBuild struct {
	modfile string
	tags    string
	cleanup func()
}

// goArgs returns the -modfile and -tags flags for go build or go run.
func (b gioBuild) goArgs() []string {
	a := giopatch.ModuleFlags(b.modfile, runtime.GOOS)
	if b.tags != "" {
		a = append(a, "-tags", b.tags)
	}
	return a
}

// prepareGio readies Gio for a build of target: giode's patched copy,
// with the giode_gio tag that reaches its hooks (Config.Underlay), and
// the nometal tag for app.renderer = "opengl" on Apple targets.
func prepareGio(c *config.Config, target string) (gioBuild, error) {
	b := gioBuild{tags: c.App.Tags, cleanup: func() {}}
	apple := target == "macos" || target == "dmg" || target == "mas" || target == "mas-app" || target == "ios" || target == "ios-sim" ||
		(target == "desktop" && runtime.GOOS == "darwin")
	if c.App.Renderer == "opengl" && apple {
		b.tags = addTag(b.tags, "nometal")
	}
	enabled := c.App.GioPatches == nil || *c.App.GioPatches
	android := target == "android" || target == "aab"
	if android {
		// Gio also uses nowayland to guard Android's Vulkan surface
		// binding. This desktop tag must stay out of Android builds.
		tags := strings.FieldsFunc(b.tags, func(r rune) bool { return r == ',' || r == ' ' })
		b.tags = strings.Join(slices.DeleteFunc(tags, func(tag string) bool { return tag == "nowayland" }), ",")
	}
	if android && c.Android.GioPatches != nil && !*c.Android.GioPatches {
		enabled = false
	}
	if !enabled {
		return b, nil
	}
	done := progress.Begin("Preparing patched Gio")
	modfile, cleanup, err := giopatch.Prepare(c.Dir, giopatch.All)
	done(err)
	switch {
	case errors.Is(err, giopatch.ErrSkipped):
		progress.Logf("building against plain Gio, without giode's patches (%v); Config.Underlay and Config.Renderer won't work", err)
		return b, nil
	case err != nil:
		return b, fmt.Errorf("patching Gio: %w (set app.gio_patches = false to skip)", err)
	}
	if verbose {
		fmt.Fprintf(os.Stderr, "  building against patched Gio (%s)\n", modfile)
	}
	b.modfile, b.cleanup = modfile, cleanup
	b.tags = addTag(addTag(addTag(addTag(addTag(addTag(addTag(addTag(addTag(addTag(b.tags, giopatch.Tag), giopatch.Tag2), giopatch.Tag3), giopatch.TagReturnKey), giopatch.TagDragSource), giopatch.TagA11y), giopatch.TagAutofill), giopatch.TagWindow), giopatch.TagFrame), giopatch.TagClear)
	return b, nil
}

// addTag adds a build tag to a comma or space separated list.
func addTag(tags, tag string) string {
	fields := strings.FieldsFunc(tags, func(r rune) bool { return r == ',' || r == ' ' })
	if slices.Contains(fields, tag) {
		return strings.Join(fields, ",")
	}
	return strings.Join(append(fields, tag), ",")
}
