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
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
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

func (c Config) latest(ctx context.Context, want selection) (release, error) {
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
	r, err := c.latest(ctx, want)
	if err != nil || r.Tag == "" {
		return "", err
	}
	if store() {
		if c.Notify != nil {
			c.Notify(r.Tag + " is available. Check your store for updates.")
		}
		return r.Tag, nil
	}
	target := executable()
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
	if a.Name == "" {
		return "", fmt.Errorf("no compatible %s asset for %s", kind, r.Tag)
	}
	// Android's default /data/local/tmp is inaccessible to ordinary apps.
	var cache string
	if runtime.GOOS == "android" {
		cache, err = os.UserCacheDir()
		if err != nil {
			return "", err
		}
		if err = os.MkdirAll(cache, 0700); err != nil {
			return "", err
		}
	}
	dir, err := os.MkdirTemp(cache, "giode-update-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	path, err := c.download(ctx, r, a, dir)
	if err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	if store() || target != executable() {
		return "", errors.New("installation changed during download")
	}
	if err = apply(ctx, c, r, target, path); err != nil {
		return "", err
	}
	if c.Notify != nil {
		switch {
		case runtime.GOOS == "android":
			c.Notify("Confirm " + r.Tag + " in the Android package installer.")
		case kind == "setup":
			c.Notify(r.Tag + " will install when you quit.")
		default:
			c.Notify(r.Tag + " installed. The next launch will use the new version.")
		}
	}
	return r.Tag, nil
}

// Service joins manual and scheduled checks for one running application.
type Service struct {
	cfg       Config
	mu        sync.Mutex
	cancel    context.CancelFunc
	active    *check
	installed string
	notified  string
}

type check struct {
	done    chan struct{}
	message string
	err     error
}

// NewService starts with scheduling disabled. Check works independently
// of the scheduling preference.
func (c Config) NewService() *Service { return &Service{cfg: c} }

func (c Config) Start() *Service {
	s := c.NewService()
	s.SetEnabled(true)
	return s
}

// Check returns a status for the UI. A successfully staged installation is
// reused until restart. Store checks can discover later versions.
func (s *Service) Check(ctx context.Context) (string, error) {
	return s.check(ctx, Managed, install)
}

func (s *Service) check(ctx context.Context, store func() bool, apply func(context.Context, Config, release, string, string) error) (string, error) {
	if v, _ := version(s.cfg.Version); v == "" {
		return "Updates are disabled for development builds.", nil
	}
	s.mu.Lock()
	if s.installed != "" {
		s.mu.Unlock()
		return s.installed, nil
	}
	if pending := s.active; pending != nil {
		s.mu.Unlock()
		select {
		case <-pending.done:
			return pending.message, pending.err
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	pending := &check{done: make(chan struct{})}
	s.active = pending
	s.mu.Unlock()

	cfg := s.cfg
	cfg.Notify = func(msg string) { pending.message = msg }
	managed := false
	tag, err := cfg.run(ctx, selection{}, func() bool { managed = store(); return managed }, apply)
	pending.err = err
	if err != nil {
		pending.message = "Update failed. Please try again."
	} else if tag == "" {
		pending.message = "You’re up to date."
	}

	s.mu.Lock()
	notify := tag != "" && tag != s.notified
	if tag != "" {
		s.notified = tag
		if !managed {
			s.installed = pending.message
		}
	}
	s.active = nil
	close(pending.done)
	s.mu.Unlock()
	if notify && s.cfg.Notify != nil {
		s.cfg.Notify(pending.message)
	}
	return pending.message, err
}

func (s *Service) Stop() { s.SetEnabled(false) }
func (s *Service) SetEnabled(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if v, _ := version(s.cfg.Version); v == "" || (s.cancel != nil) == on {
		return
	}
	if !on {
		s.cancel()
		s.cancel = nil
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	go func() {
		timer := time.NewTimer(3 * time.Second)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
			_, err := s.Check(ctx)
			if err != nil && ctx.Err() == nil {
				log.Printf("%s update: %v", s.cfg.Name, err)
			}
			s.mu.Lock()
			done := s.installed != ""
			s.mu.Unlock()
			if done {
				return
			}
			timer.Reset(6 * time.Hour)
		}
	}()
}
