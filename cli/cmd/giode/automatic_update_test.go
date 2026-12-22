package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAutomaticUpdateSkipsDevelopmentAndPinnedBuilds(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LOCALAPPDATA", dir)
	t.Setenv("HOME", dir)
	old := version
	defer func() { version = old }()
	for _, tc := range []struct{ version, command, ci, disabled string }{
		{"", "build", "", ""},
		{"v2.0.0", "build", "true", ""},
		{"v2.0.0", "build", "", "1"},
		{"v2.0.0", "self-update", "", ""},
		{"v2.0.0", "lsp", "", ""},
	} {
		version = tc.version
		t.Setenv("CI", tc.ci)
		t.Setenv("GIODE_NO_UPDATE", tc.disabled)
		automaticUpdate(tc.command)
		cache, err := os.UserCacheDir()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = os.Stat(filepath.Join(cache, "giode", "last-cli-check")); !os.IsNotExist(err) {
			t.Errorf("unexpected update for %+v", tc)
		}
	}
}
