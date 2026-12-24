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
	"testing/synctest"
	"time"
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
			body, _ := json.Marshal([]release{{Tag: "apps"}, {Tag: "v2.8.0"}, {Tag: "v2.9.0", Draft: true, Assets: []asset{a}}, {Tag: "v2.0.0", Draft: test == "unreleased", Assets: []asset{a}}})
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
			tag, err := c.run(context.Background(), selection{}, func() bool { checks++; return test == "store" || test == "store-at-install" && checks == 2 }, func(_ context.Context, _ Config, _ release, _, path string) error {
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

func TestServiceChecks(t *testing.T) {
	for _, scenario := range []string{"direct", "store", "changed", "tampered", "cancel"} {
		managed := scenario == "store"
		t.Run(scenario, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				notices, requests, installs := 0, 0, 0
				s := Config{Repo: "giode", Name: "giode", Version: "v2.0.0", Notify: func(string) { notices++ }}.NewService()
				store := func() bool { return managed }
				apply := func(context.Context, Config, release, string, string) error { installs++; return nil }
				ext := ".tar.gz"
				if runtime.GOOS == "windows" {
					ext = ".zip"
				}
				name := "giode_" + runtime.GOOS + "_" + runtime.GOARCH + ext
				url := "https://github.com/xmhrnx/giode/releases/download/v2.1.0/" + name
				data := "archive"
				a := asset{Name: name, URL: url, State: "uploaded", Size: int64(len(data)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data)))}
				r := release{Tag: "v2.1.0", Assets: []asset{a}}
				body, _ := json.Marshal([]release{r})
				old := client
				defer func() { client = old }()
				started, proceed := make(chan struct{}), make(chan struct{})
				client = &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
					requests++
					if requests == 1 {
						close(started)
						<-proceed
					}
					b := string(body)
					if req.URL.String() == url {
						b = data
					}
					if strings.Contains(req.URL.Path, "/tags/") {
						raw, _ := json.Marshal(r)
						b = string(raw)
					}
					return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(b))}, nil
				})}
				s.store = store
				s.apply = apply
				s.SetEnabled(true)
				defer s.Stop()
				synctest.Wait()
				time.Sleep(4 * time.Second)
				<-started
				s.Begin(Check)
				s.Begin(Download)
				s.Begin(Install)
				close(proceed)
				synctest.Wait()
				if requests != 1 || notices != 1 || installs != 0 || !strings.Contains(s.Status().Message, r.Tag) {
					t.Fatal("check must only request metadata", s.Status(), requests, notices, installs)
				}
				if managed {
					s.Begin(Download)
					s.Begin(Install)
					synctest.Wait()
					if requests != 1 || installs != 0 || s.Status().Action != Check {
						t.Fatal("store bypass")
					}
					return
				}
				if s.Status().Action != Download {
					t.Fatal(s.Status())
				}
				s.Begin(Install)
				s.Begin(Download)
				s.Begin(Download)
				synctest.Wait()
				if requests != 2 || installs != 0 || s.Status().Action != Install {
					t.Fatal("download must wait for install", s.Status(), requests, installs)
				}
				path := s.pkg.path
				expected := 1
				switch scenario {
				case "tampered":
					if err := os.WriteFile(path, []byte("Archive"), 0600); err != nil {
						t.Fatal(err)
					}
					expected = 0
				case "changed":
					managed = true
					expected = 0
				case "cancel":
					s.Cancel()
					expected = 0
				}
				s.Begin(Install)
				s.Begin(Install)
				synctest.Wait()
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal("staged file retained")
				}
				if installs != expected || requests != 2 {
					t.Fatal("unexpected installation", installs, requests)
				}
			})
		})
	}
}

// Releases are published before their packages finish building.
func TestLatestNeedsPackage(t *testing.T) {
	kind := format(executable(), Config{Repo: "demo", Name: "Demo"})
	file := map[string]string{
		"tar": "Demo-v1.1.0-linux-" + runtime.GOARCH + ".tar.gz",
		"dmg": "Demo-1.1.0-universal.dmg",
		"exe": "Demo.exe",
	}[kind]
	if file == "" || kind == "exe" && runtime.GOARCH != "amd64" {
		t.Skip("no fixture for " + kind)
	}
	ready := asset{Name: file, State: "uploaded"}
	for _, tc := range []struct {
		name    string
		managed bool
		newest  []asset
		want    string
	}{
		{"no packages yet", false, nil, "v1.1.0"},
		{"other platform only", false, []asset{{Name: "Demo.ipa", State: "uploaded"}}, "v1.1.0"},
		{"upload in progress", false, []asset{{Name: strings.Replace(file, "1.1.0", "1.2.0", 1), State: "starter"}}, "v1.1.0"},
		{"store", true, nil, "v1.2.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal([]release{{Tag: "v1.2.0", Assets: tc.newest}, {Tag: "v1.1.0", Assets: []asset{ready}}})
			if err != nil {
				t.Fatal(err)
			}
			old := client
			t.Cleanup(func() { client = old })
			client = &http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
			})}
			r, err := Config{Repo: "demo", Name: "Demo", Version: "v1.0.0"}.latest(t.Context(), selection{}, tc.managed)
			if err != nil || r.Tag != tc.want {
				t.Fatalf("got %q, %v; want %q", r.Tag, err, tc.want)
			}
		})
	}
}
