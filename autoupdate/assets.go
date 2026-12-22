package autoupdate

import (
	"runtime"
	"strings"
)

// Prefer exact release names. Never guess between architectures or pick
// a store package, debug symbols, a source archive or a different program.
func pick(c Config, r release, kind, arch string) asset {
	name := strings.ToLower(c.Name)
	tag := strings.ToLower(r.Tag)
	ver := strings.TrimPrefix(tag, "v")
	base, _ := version(tag)
	short := strings.TrimPrefix(base, "v")
	var names []string
	switch kind {
	case "cli":
		ext := ".tar.gz"
		if runtime.GOOS == "windows" {
			ext = ".zip"
		}
		names = []string{"giode_" + runtime.GOOS + "_" + arch + ext}
	case "apk":
		names = []string{name + ".apk", name + "-" + tag + "-android.apk"}
	case "dmg":
		names = []string{name + "-" + short + "-universal.dmg", name + "-" + tag + "-macos-universal.dmg", name + "-" + ver + "-macos-" + arch + ".dmg", name + "-" + tag + "-darwin-" + arch + ".zip"}
	case "setup":
		names = []string{name + "-" + short + "-" + arch + "-setup.exe", name + "-" + tag + "-windows-" + arch + "-setup.exe", name + "-" + ver + "-windows-" + arch + "-setup.exe"}
	case "zip":
		names = []string{name + "-" + tag + "-windows-" + arch + ".zip", name + "-" + ver + "-windows-" + arch + ".zip"}
	case "exe":
		suffix := "-" + arch
		if arch == "amd64" {
			suffix = ""
		}
		names = []string{name + suffix + ".exe"}
	case "tar":
		names = []string{name + "-" + tag + "-linux-" + arch + ".tar.gz", name + "-" + ver + "-linux-" + arch + ".tar.gz"}
	case "run":
		names = []string{name + "-" + ver + "-linux-" + arch + "-setup.run"}
	case "deb", "rpm":
		names = []string{name + "-" + tag + "-linux-" + arch + "." + kind}
		for _, a := range r.Assets {
			file := strings.ToLower(a.Name)
			prefix, suffix := name+"_"+short+"-", "_"+arch+".deb"
			if kind == "rpm" {
				prefix, suffix = name+"-"+short+"-", "."+map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[arch]+".rpm"
			}
			if n, ok := strings.CutPrefix(file, prefix); ok {
				if build, ok := strings.CutSuffix(n, suffix); ok && build != "" && strings.Trim(build, "0123456789") == "" {
					names = append(names, file)
				}
			}
		}
	}
	for _, want := range names {
		for _, a := range r.Assets {
			if strings.EqualFold(a.Name, want) {
				return a
			}
		}
	}
	return asset{}
}
