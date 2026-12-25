package config

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/xmhrnx/giode/v2/cli/internal/fontpack"
)

// Fonts makes the fonts in the app smaller.
type Fonts struct {
	// Files are the font files the app embeds (go:embed), as paths or
	// patterns relative to giode.toml. Builds embed compressed copies
	// in their place; the files themselves stay as they are.
	Files []string `toml:"files"`
	// Characters are the characters to keep in them: names of sets
	// (latin, latin-ext, greek, cyrillic) and ranges like "U+E000-F8FF".
	// Empty keeps all.
	Characters []string `toml:"characters"`
	// Go false leaves the Go fonts out of the app. Text in no font the
	// app registers then uses the system's.
	Go *bool `toml:"go"`
}

// noGoFontTag is giopatch.TagNoGoFont.
const noGoFontTag = "giode_nogofont"

// setTag adds the tag of apps without the Go fonts to the app's.
func (f Fonts) setTag(tags string) string {
	if On(f.Go, true) {
		return tags
	}
	fields := strings.FieldsFunc(tags, func(r rune) bool { return r == ',' || r == ' ' })
	if slices.Contains(fields, noGoFontTag) {
		return tags
	}
	return strings.Join(append(fields, noGoFontTag), ",")
}

func (f Fonts) validate() []error {
	var errs []error
	if _, err := fontpack.ParseCharacters(f.Characters); err != nil {
		errs = append(errs, fmt.Errorf("fonts.characters: %w", err))
	}
	if len(f.Characters) > 0 && len(f.Files) == 0 {
		errs = append(errs, fmt.Errorf("fonts.characters needs fonts.files, the fonts to keep them in"))
	}
	return errs
}

// FontFiles returns the files fonts.files names, sorted.
func (c *Config) FontFiles() ([]string, error) {
	var out []string
	for _, pattern := range c.Fonts.Files {
		found, err := filepath.Glob(c.Path(filepath.FromSlash(pattern)))
		if err != nil {
			return nil, fmt.Errorf("fonts.files: %q: %w", pattern, err)
		}
		if len(found) == 0 {
			return nil, fmt.Errorf("fonts.files: no file matches %q", pattern)
		}
		for _, f := range found {
			if f, err = filepath.Abs(f); err != nil {
				return nil, err
			}
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return slices.Compact(out), nil
}
