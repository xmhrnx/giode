// Package autoupdate installs published GitHub releases without interrupting
// the running application. Store copies only request release metadata.
package autoupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

// Config is fixed by the application, never read from a feed or user settings.
type Config struct {
	Repo, Name, Version string
	Notify              func(string)
}

var validName = regexp.MustCompile("^[a-zA-Z0-9_-]+$")
var versionPattern = regexp.MustCompile("^v?([0-9]+[.][0-9]+[.][0-9]+)(?:[.]([0-9]+)|(-[a-zA-Z0-9.]+))?$")

// Giode accepts a fourth, numeric release component as a build number.
// Keep it separate from the CI run number, which is unrelated.
func version(tag string) (string, uint64) {
	m := versionPattern.FindStringSubmatch(tag)
	if m == nil {
		return "", 0
	}
	v := "v" + m[1] + m[3]
	if !semver.IsValid(v) {
		return "", 0
	}
	if m[2] == "" {
		return v, 0
	}
	n, err := strconv.ParseUint(m[2], 10, 64)
	if err != nil {
		return "", 0
	}
	return v, n
}

func newer(a, b string) bool {
	x, i := version(a)
	y, j := version(b)
	if x == "" || y == "" {
		return false
	}
	cmp := semver.Compare(x, y)
	return cmp > 0 || cmp == 0 && i > j
}

type asset struct {
	Name, Digest, State string
	Size                int64
	URL                 string `json:"browser_download_url"`
}
type release struct {
	Tag               string `json:"tag_name"`
	Draft, Prerelease bool
	Assets            []asset
}

const maxSize = 2 << 30

var client = &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
	h := req.URL.Hostname()
	if len(via) > 5 || req.URL.Scheme != "https" || !(h == "github.com" || h == "api.github.com" || strings.HasSuffix(h, ".githubusercontent.com")) {
		return errors.New("untrusted release redirect")
	}
	return nil
}}

func get(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Giode-Update")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("GitHub: %s", res.Status)
	}
	return res.Body, nil
}

type selection struct {
	tag   string
	force bool
}

// latest skips releases this installation cannot use, such as one whose
// packages are still building. Stores publish their own packages, so managed
// copies only compare versions.
func (c Config) latest(ctx context.Context, want selection, managed bool) (release, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	url := "https://api.github.com/repos/xmhrnx/" + c.Repo + "/releases?per_page=10"
	if want.tag != "" {
		if v, _ := version(want.tag); v == "" {
			return release{}, errors.New("invalid release tag")
		}
		url = "https://api.github.com/repos/xmhrnx/" + c.Repo + "/releases/tags/" + want.tag
	}
	body, err := get(ctx, url)
	if err != nil {
		return release{}, err
	}
	defer body.Close()
	var releases []release
	dec := json.NewDecoder(io.LimitReader(body, 8<<20))
	if want.tag != "" {
		var r release
		if err := dec.Decode(&r); err != nil {
			return release{}, err
		}
		if r.Tag != want.tag || r.Draft {
			return release{}, errors.New("requested release is unavailable")
		}
		if !want.force && strings.TrimPrefix(c.Version, "v") == strings.TrimPrefix(r.Tag, "v") {
			return release{}, nil
		}
		return r, nil
	}
	if err = dec.Decode(&releases); err != nil {
		return release{}, err
	}
	var best release
	for _, r := range releases {
		v, _ := version(r.Tag)
		if r.Draft || v == "" || (!newer(r.Tag, c.Version) && !(want.force && strings.TrimPrefix(r.Tag, "v") == strings.TrimPrefix(c.Version, "v"))) {
			continue
		}
		if c.Repo == "giode" {
			current, _ := version(c.Version)
			if semver.Prerelease(current) == "" && (r.Prerelease || semver.Prerelease(v) != "") {
				continue
			}
			if !strings.HasPrefix(v, "v2.") || pick(c, r, "cli", runtime.GOARCH).Name == "" {
				continue
			}
		} else if r.Prerelease || semver.Prerelease(v) != "" {
			continue
		} else if !managed {
			if _, _, err := c.match(r, executable()); err != nil {
				continue
			}
		}
		if best.Tag == "" || newer(r.Tag, best.Tag) {
			best = r
		}
	}
	return best, nil
}

// A private temporary directory also isolates Windows installers from
// unrelated DLLs. Never use a server-supplied path as a local filename.
func (c Config) download(ctx context.Context, r release, a asset, dir string) (string, error) {
	expected := "https://github.com/xmhrnx/" + c.Repo + "/releases/download/" + r.Tag + "/" + a.Name
	hash, ok := strings.CutPrefix(a.Digest, "sha256:")
	if !ok || len(hash) != 64 || a.Size <= 0 || a.Size > maxSize || a.State != "uploaded" || a.URL != expected || strings.ContainsAny(a.Name, "/\\?#%") {
		return "", errors.New("invalid or unverifiable release asset")
	}
	src, err := get(ctx, expected)
	if err != nil {
		return "", err
	}
	defer src.Close()
	path := filepath.Join(dir, "update"+filepath.Ext(a.Name))
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, h), io.LimitReader(src, a.Size+1))
	closeErr := dst.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	if n != a.Size || hex.EncodeToString(h.Sum(nil)) != hash {
		return "", errors.New("release size or SHA-256 mismatch")
	}
	return path, nil
}

func executable() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	p, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return ""
	}
	return p
}

// Managed fails closed for ambiguous store identities.
func Managed() bool { return managed(executable()) }

// Run checks once. A nonempty tag means a store was notified or the
// verified update was handed to the OS. No running process is terminated.
func (c Config) Run(ctx context.Context) (string, error) {
	return c.run(ctx, selection{}, Managed, install)
}

// RunTarget is for explicit requests such as giode self-update [version].
// An empty tag follows the normal release channel. Force permits reinstalling
// the current version. Neither option bypasses store or integrity checks.
func (c Config) RunTarget(ctx context.Context, tag string, force bool) (string, error) {
	if v, _ := version(c.Version); v == "" {
		return "", errors.New("self-update requires a release build")
	}
	return c.run(ctx, selection{tag: tag, force: force}, Managed, install)
}

func (c Config) run(ctx context.Context, want selection, store func() bool, apply func(context.Context, Config, release, string, string) error) (string, error) {
	if v, _ := version(c.Version); v == "" || !validName.MatchString(c.Repo) || !validName.MatchString(c.Name) {
		return "", nil
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	managed := store()
	r, err := c.latest(ctx, want, managed)
	if err != nil || r.Tag == "" {
		return "", err
	}
	if managed {
		if c.Notify != nil {
			c.Notify(r.Tag + " is available. Check your store for updates.")
		}
		return r.Tag, nil
	}
	pkg, err := c.prepare(ctx, r)
	if err != nil {
		return "", err
	}
	defer pkg.discard()
	if err = ctx.Err(); err != nil {
		return "", err
	}
	if store() || pkg.target != executable() {
		return "", errors.New("installation changed during download")
	}
	if err = apply(ctx, c, r, pkg.target, pkg.path); err != nil {
		return "", err
	}
	if c.Notify != nil {
		c.Notify(pkg.success())
	}
	return r.Tag, nil
}

type staged struct {
	release                 release
	asset                   asset
	target, kind, dir, path string
}

// match finds the uploaded package for the installation at target.
func (c Config) match(r release, target string) (asset, string, error) {
	kind := format(target, c)
	if c.Repo == "giode" {
		kind = "cli"
	}
	a := pick(c, r, kind, runtime.GOARCH)
	// Some desktop releases distribute only packages. A portable copy in
	// the user's home must replace only itself, never install system-wide.
	if a.Name == "" && kind == "tar" && runtime.GOOS == "linux" {
		a = pick(c, r, "deb", runtime.GOARCH)
	}
	if a.Name == "" || a.State != "uploaded" {
		return asset{}, kind, fmt.Errorf("no compatible %s asset for %s", kind, r.Tag)
	}
	return a, kind, nil
}

func (c Config) prepare(ctx context.Context, r release) (*staged, error) {
	target := executable()
	a, kind, err := c.match(r, target)
	if err != nil {
		return nil, err
	}
	// Android's default /data/local/tmp is inaccessible to ordinary apps.
	var cache string
	if runtime.GOOS == "android" {
		cache, err = os.UserCacheDir()
		if err != nil {
			return nil, err
		}
		if err = os.MkdirAll(cache, 0700); err != nil {
			return nil, err
		}
	}
	dir, err := os.MkdirTemp(cache, "giode-update-*")
	if err != nil {
		return nil, err
	}

	path, err := c.download(ctx, r, a, dir)
	if err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	return &staged{r, a, target, kind, dir, path}, nil
}

func (p *staged) discard() {
	if p != nil {
		os.RemoveAll(p.dir)
	}
}

func (p *staged) success() string {
	switch {
	case runtime.GOOS == "android":
		return "Confirm " + p.release.Tag + " in the Android package installer."
	case p.kind == "setup":
		return p.release.Tag + " will install when you quit."
	default:
		return p.release.Tag + " installed. The next launch will use the new version."
	}
}

// Recheck the exact file after it has been waiting for the install click.
func (p *staged) verify() error {
	info, err := os.Lstat(p.path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != p.asset.Size {
		return errors.New("downloaded package changed")
	}
	f, err := os.Open(p.path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, p.asset.Size+1))
	if err != nil || n != p.asset.Size || "sha256:"+hex.EncodeToString(h.Sum(nil)) != p.asset.Digest {
		return errors.New("downloaded package failed verification")
	}
	return nil
}
