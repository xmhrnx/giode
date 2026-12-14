package xtool

import (
	"strings"
	"testing"
)

func TestCompilerEnv(t *testing.T) {
	sdk := SDK{Clang: "/bin/clang", Sysroot: "/My Tools/MacOSX.sdk", Bin: "/My Tools/bin", Resources: "/clang/19"}
	for arch, cpu := range map[string]string{"arm64": "arm64", "amd64": "x86_64"} {
		env, err := sdk.Env(arch, 13)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range []string{"--target=" + cpu + "-apple-macos13.0", `-isysroot "/My Tools/MacOSX.sdk"`,
			`"-B/My Tools/bin"`, "-resource-dir /clang/19", "-fuse-ld=lld"} {
			if !strings.Contains(env[0], v) || !strings.Contains(env[1], v) {
				t.Errorf("missing %q: %v", v, env)
			}
		}
	}
	if _, err := sdk.Env("386", 11); err == nil {
		t.Fatal("unsupported architecture accepted")
	}
}
