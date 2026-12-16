package giopatch

import (
	"slices"
	"testing"
)

func TestOverlayModuleFlags(t *testing.T) {
	for _, tc := range []struct {
		file, flags string
		writable    bool
	}{
		{"", "-overlay=o.json", false},
		{"temporary.mod", "", false},
		{"temporary.mod", "-overlay=o.json", true},
		{"temporary.mod", "-overlay=o.json -mod=readonly", false},
	} {
		t.Setenv("GOFLAGS", tc.flags)
		args := ModuleFlags(tc.file, "windows")
		if slices.Contains(ModuleFlags(tc.file, "linux"), "-mod=mod") {
			t.Fatal("unexpected module resolution change for Linux")
		}
		if slices.Contains(args, "-mod=mod") != tc.writable || (tc.file == "" && len(args) > 0) {
			t.Errorf("%+v: got %v", tc, args)
		}
	}
}
