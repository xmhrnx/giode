package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/xmhrnx/giode/v2/cli/internal/config"
	"github.com/xmhrnx/giode/v2/cli/internal/fontpack"
	"github.com/xmhrnx/giode/v2/cli/internal/progress"
)

// packFonts packs the app's fonts.files and returns the smaller copies
// to build with, by file. They're cached: only changed fonts are packed
// again.
func packFonts(c *config.Config) (map[string]string, error) {
	files, err := c.FontFiles()
	if err != nil || len(files) == 0 {
		return nil, err
	}
	chars, err := fontpack.ParseCharacters(c.Fonts.Characters)
	if err != nil {
		return nil, err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	cache = filepath.Join(cache, "giode", "fonts")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return nil, err
	}
	packed, errs := make([]string, len(files)), make([]error, len(files))
	var wg sync.WaitGroup
	for i, f := range files {
		wg.Go(func() {
			if packed[i], errs[i] = packFont(cache, f, chars); errs[i] != nil {
				errs[i] = fmt.Errorf("fonts.files: %s: %w", relPath(f), errs[i])
			}
		})
	}
	wg.Wait()
	out := map[string]string{}
	for i, f := range files {
		if errs[i] != nil {
			return nil, errs[i]
		}
		if packed[i] != "" {
			out[f] = packed[i]
		}
	}
	return out, nil
}

// packFont returns the packed copy of a font in the cache, or "" when
// it's no smaller.
func packFont(cache, file string, chars fontpack.Characters) (string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	fmt.Fprintln(h, fontpack.Version, chars)
	h.Write(data)
	dst := filepath.Join(cache, fmt.Sprintf("%x.woff", h.Sum(nil)[:16]))
	if fi, err := os.Stat(dst); err == nil {
		if fi.Size() >= int64(len(data)) {
			return "", nil
		}
		return dst, nil
	}
	res, err := fontpack.Pack(data, chars)
	if err != nil {
		return "", err
	}
	// Builds running at once may pack the same font.
	tmp, err := os.CreateTemp(cache, "font-")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(res.Data)
	if err2 := tmp.Close(); err == nil {
		err = err2
	}
	if err == nil {
		err = os.Rename(tmp.Name(), dst)
	}
	if err != nil {
		return "", err
	}
	note := ""
	if res.Whole != "" {
		note = ", with all its characters: " + res.Whole
	}
	progress.Logf("font %s: %d KB, from %d KB%s", filepath.Base(file), (len(res.Data)+1023)/1024, (len(data)+1023)/1024, note)
	if len(res.Data) >= len(data) {
		return "", nil
	}
	return dst, nil
}

// addToOverlay adds files to a Go overlay.
func addToOverlay(manifest string, files map[string]string) error {
	var overlay struct{ Replace map[string]string }
	data, err := os.ReadFile(manifest)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &overlay); err != nil {
		return err
	}
	if overlay.Replace == nil {
		overlay.Replace = map[string]string{}
	}
	for from, to := range files {
		overlay.Replace[from] = to
	}
	if data, err = json.Marshal(overlay); err != nil {
		return err
	}
	return os.WriteFile(manifest, data, 0o600)
}
