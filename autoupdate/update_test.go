package autoupdate

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestVersions(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"v1.0.1.2", "1.0.1.1", true}, {"v1.2.0", "v1.2.0.4", false}, {"v1.0.1.1", "v1.0.1.1", false},
		{"v1.0.1", "dev", false}, {"v2.0.0-alpha.12", "v2.0.0-alpha.2", true}, {"v2.0.0", "v2.0.0-alpha.2", true},
		{"v1.0.0", "v2.0.0", false}, {"v2.0.0/../../abc", "v1.0.0", false},
	} {
		if newer(tc.a, tc.b) != tc.want {
			t.Errorf("%s vs %s", tc.a, tc.b)
		}
	}
}

func TestReleaseAssets(t *testing.T) {
	for _, tc := range []struct{ name, kind, arch, file string }{
		{"DataDoc", "deb", "amd64", "datadoc_1.0.1-18_amd64.deb"},
		{"Orchard", "rpm", "arm64", "orchard-1.0.1-17.aarch64.rpm"},
		{"AnyFile", "setup", "amd64", "AnyFile-v1.0.1-windows-amd64-setup.exe"},
		{"Sonora", "dmg", "arm64", "sonora-v1.0.1-darwin-arm64.zip"},
		{"Sonora", "zip", "arm64", "sonora-v1.0.1-windows-arm64.zip"},
		{"Coffer", "dmg", "amd64", "Coffer-1.0.1-universal.dmg"},
		{"GoPlay", "run", "arm64", "GoPlay-1.0.1-linux-arm64-setup.run"},
		{"GoCode", "exe", "arm64", "GoCode-arm64.exe"},
		{"GoScan", "apk", "arm64", "GoScan.apk"},
		{"pocket-agent", "apk", "arm64", "pocket-agent.apk"},
	} {
		r := release{Tag: "v1.0.1", Assets: []asset{{Name: "different.apk"}, {Name: "GoCode.exe"}, {Name: tc.file}}}
		if got := pick(Config{Name: tc.name}, r, tc.kind, tc.arch).Name; got != tc.file {
			t.Errorf("%s got %s", tc.file, got)
		}
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPipeline(t *testing.T) {
	for _, test := range []string{"store", "current", "direct", "corrupt", "wrong-url", "no-digest", "store-at-install", "unreleased"} {
		t.Run(test, func(t *testing.T) {
			c := Config{Repo: "giode", Name: "giode", Version: "v2.0.0-alpha.1"}
			ext := ".tar.gz"
			if runtime.GOOS == "windows" {
				ext = ".zip"
			}
			name := "giode_" + runtime.GOOS + "_" + runtime.GOARCH + ext
			data := "release"
			url := "https://github.com/xmhrnx/giode/releases/download/v2.0.0/" + name
			a := asset{Name: name, State: "uploaded", Size: int64(len(data)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data))), URL: url}
			switch test {
			case "current":
				c.Version = "v2.0.0"
			case "corrupt":
				data = "Release"
			case "wrong-url":
				a.URL = "https://example.org/" + name
			case "no-digest":
				a.Digest = ""
			}
			body, _ := json.Marshal([]release{{Tag: "v2.0.0", Draft: test == "unreleased", Assets: []asset{a}}})
			requests, checks, applied := 0, 0, false
			old := client
			defer func() { client = old }()
			client = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				requests++
				var b string
				switch r.URL.String() {
				case "https://api.github.com/repos/xmhrnx/giode/releases?per_page=10":
					b = string(body)
				case url:
					b = data
				default:
					t.Fatal(r.URL)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(b))}, nil
			})}
			tag, err := c.run(context.Background(), func() bool { checks++; return test == "store" || test == "store-at-install" && checks == 2 }, func(_ context.Context, _ Config, _ release, _, path string) error {
				got, e := os.ReadFile(path)
				if e != nil || string(got) != "release" {
					t.Fatal("incorrect payload")
				}
				applied = true
				return nil
			})
			success := test == "direct" || test == "store"
			if applied != (test == "direct") || success != (tag != "") || (err == nil) != (success || test == "current" || test == "unreleased") {
				t.Fatal(applied, tag, err)
			}
			want := 1
			if test == "direct" || test == "corrupt" || test == "store-at-install" {
				want = 2
			}
			if requests != want {
				t.Fatalf("%d HTTP requests, want %d", requests, want)
			}
		})
	}
}
