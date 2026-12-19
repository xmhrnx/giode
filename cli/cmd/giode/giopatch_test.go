package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/xmhrnx/giode/v2/cli/internal/config"
)

func TestPrepareGioOmitsNowaylandForAndroid(t *testing.T) {
	c := &config.Config{}
	c.App.Tags = "custom,nowayland extra"
	patches := false
	c.App.GioPatches = &patches
	for _, target := range []string{"android", "aab", "linux"} {
		t.Run(target, func(t *testing.T) {
			build, err := prepareGio(c, target)
			if err != nil {
				t.Fatal(err)
			}
			tags := strings.FieldsFunc(build.tags, func(r rune) bool { return r == ',' || r == ' ' })
			if slices.Contains(tags, "nowayland") != (target == "linux") ||
				!slices.Contains(tags, "custom") || !slices.Contains(tags, "extra") {
				t.Fatalf("unexpected build tags for %s: %v", target, tags)
			}
		})
	}
}
