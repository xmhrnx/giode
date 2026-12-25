package fontpack

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Characters is a set of characters, as inclusive ranges.
type Characters [][2]rune

// Contains reports whether r is in the set.
func (c Characters) Contains(r rune) bool {
	for _, x := range c {
		if x[0] <= r && r <= x[1] {
			return true
		}
	}
	return false
}

// always are kept in every font that has them: spaces, and what text
// layout itself puts in (hyphens, the ellipsis, the dotted circle).
var always = Characters{{' ', ' '}, {0xa0, 0xa0}, {0x200b, 0x200d}, {0x2010, 0x2011}, {0x2026, 0x2026}, {0x25cc, 0x25cc}}

// Sets are the named sets ParseCharacters knows. Latin has the
// punctuation, currency signs and arrows interfaces use.
var Sets = map[string]Characters{
	"latin": {
		{0, 0x24f}, {0x2b0, 0x36f}, {0x2000, 0x206f}, {0x20a0, 0x20cf}, {0x2100, 0x214f},
		{0x2190, 0x21ff}, {0x2212, 0x2212}, {0x2215, 0x2215}, {0xfb00, 0xfb06}, {0xfeff, 0xfeff}, {0xfffd, 0xfffd},
	},
	// Vietnamese, and transliteration.
	"latin-ext": {{0x250, 0x2af}, {0x1d00, 0x1dbf}, {0x1e00, 0x1eff}, {0x2c60, 0x2c7f}, {0xa720, 0xa7ff}},
	"greek":     {{0x370, 0x3ff}, {0x1f00, 0x1fff}},
	"cyrillic":  {{0x400, 0x52f}, {0x1c80, 0x1c8f}, {0x2de0, 0x2dff}, {0xa640, 0xa69f}},
}

// ParseCharacters reads a list of set names and Unicode ranges
// ("U+E000-F8FF", "U+2713").
func ParseCharacters(list []string) (Characters, error) {
	var out Characters
	for _, s := range list {
		if set, ok := Sets[s]; ok {
			out = append(out, set...)
			continue
		}
		hex, ok := strings.CutPrefix(strings.ToUpper(s), "U+")
		from, to, isRange := strings.Cut(hex, "-")
		if !isRange {
			to = from
		}
		a, err := strconv.ParseUint(from, 16, 32)
		b, err2 := strconv.ParseUint(strings.TrimPrefix(to, "U+"), 16, 32)
		if !ok || err != nil || err2 != nil || a > b || b > utf8.MaxRune {
			names := make([]string, 0, len(Sets))
			for n := range Sets {
				names = append(names, n)
			}
			slices.Sort(names)
			return nil, fmt.Errorf("%q is neither a set (%s) nor a range like U+E000-F8FF", s, strings.Join(names, ", "))
		}
		out = append(out, [2]rune{rune(a), rune(b)})
	}
	return out, nil
}
