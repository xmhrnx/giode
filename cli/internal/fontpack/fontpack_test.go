package fontpack

import (
	"bytes"
	"encoding/binary"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/language"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"
)

func latin(t *testing.T) Characters {
	t.Helper()
	c, err := ParseCharacters([]string{"latin"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func parse(t *testing.T, data []byte) *font.Face {
	t.Helper()
	f, err := font.ParseTTF(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// shapes reports whether text can be laid out in a font: the shaper
// panics on some broken ones.
func shapes(t *testing.T, data []byte) (ok bool) {
	defer func() { ok = recover() == nil }()
	same(t, data, data, nil)
	return true
}

// same checks that packed shows text as data does, at a few weights if
// it has them.
func same(t *testing.T, data, packed []byte, chars Characters) {
	t.Helper()
	a, b := parse(t, data), parse(t, packed)
	glyphs := glyphCount(t, data)
	for _, weight := range []float32{0, 350, 700} {
		if weight != 0 {
			ld, err := ot.NewLoader(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if !ld.HasTable(ot.MustNewTag("fvar")) {
				break
			}
			v := []font.Variation{{Tag: ot.MustNewTag("wght"), Value: weight}}
			a.SetVariations(v)
			b.SetVariations(v)
		}
		for it := a.Cmap.Iter(); it.Next(); {
			r, _ := it.Char()
			g, _ := a.Cmap.Lookup(r)
			if g == 0 || int(g) >= glyphs {
				continue
			}
			keep := chars == nil || chars.Contains(r) || always.Contains(r)
			got, ok := b.Cmap.Lookup(r)
			if ok != keep || ok && got != g {
				t.Fatalf("%U is glyph %d (%v), want %d (%v)", r, got, ok, g, keep)
			}
			if keep && !reflect.DeepEqual(a.GlyphData(g), b.GlyphData(g)) {
				t.Fatalf("%U has another outline", r)
			}
		}
		var shaper shaping.HarfbuzzShaper
		for _, s := range []string{
			"AVATAR To Wa, office fjord \ufb01 affluent ffi ffl", "naïve cafe\u0301 Z\u030c 1/2 → 1st «x» — …",
			"0123456789 != => -> === <= :: www", "Łódź Çağrı ŉ ij IJ dž",
		} {
			shape := func(f *font.Face) shaping.Output {
				// Some test fonts have next to no characters, or map
				// them to glyphs they don't have.
				text := slices.DeleteFunc([]rune(s), func(r rune) bool {
					g, _ := a.Cmap.Lookup(r)
					return g == 0 || int(g) >= glyphs
				})
				return shaper.Shape(shaping.Input{
					Text: text, RunEnd: len(text), Direction: di.DirectionLTR, Face: f,
					Size: fixed.I(16), Script: language.Latin, Language: "en",
				})
			}
			x, y := shape(a), shape(b)
			if !reflect.DeepEqual(x.Glyphs, y.Glyphs) {
				t.Fatalf("%q is laid out differently", s)
			}
			for _, g := range x.Glyphs {
				if !reflect.DeepEqual(a.GlyphData(g.GlyphID), b.GlyphData(g.GlyphID)) {
					t.Fatalf("%q: glyph %d has another outline", s, g.GlyphID)
				}
			}
		}
	}
}

func glyphCount(t *testing.T, data []byte) int {
	t.Helper()
	ld, err := ot.NewLoader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	maxp, err := ld.RawTable(ot.MustNewTag("maxp"))
	if err != nil {
		t.Fatal(err)
	}
	return int(binary.BigEndian.Uint16(maxp[4:]))
}

func TestPack(t *testing.T) {
	all, err := Pack(goregular.TTF, nil)
	if err != nil {
		t.Fatal(err)
	}
	same(t, goregular.TTF, all.Data, nil)
	if len(all.Data) > len(goregular.TTF)/3 {
		t.Errorf("Go Regular: %d bytes, from %d", len(all.Data), len(goregular.TTF))
	}
	sub, err := Pack(goregular.TTF, latin(t))
	if err != nil {
		t.Fatal(err)
	}
	same(t, goregular.TTF, sub.Data, latin(t))
	if sub.Whole != "" || len(sub.Data) > len(all.Data)*4/5 {
		t.Errorf("Latin: %d bytes (%s), from %d", len(sub.Data), sub.Whole, len(all.Data))
	}
	// Packed fonts can be packed again.
	if again, err := Pack(sub.Data, latin(t)); err != nil {
		t.Error(err)
	} else {
		same(t, sub.Data, again.Data, latin(t))
	}
	if _, err := Pack(goregular.TTF, Characters{{0xe000, 0xe010}}); err == nil || !strings.Contains(err.Error(), "none of the characters") {
		t.Errorf("a font without the characters: %v", err)
	}
	for _, bad := range []string{"", "nonsense", "ttcf\x00\x01", "wOF2...."} {
		if _, err := Pack([]byte(bad), nil); err == nil {
			t.Errorf("%q packed", bad)
		}
	}
}

// TestDamaged packs damaged fonts: errors are fine, panics aren't.
func TestDamaged(t *testing.T) {
	c := latin(t)
	for i := 12; i < len(goregular.TTF); i += 1999 {
		b := bytes.Clone(goregular.TTF)
		binary.BigEndian.PutUint32(b[i&^3:], 0xffffff00)
		Pack(b, c)
		Pack(b[:i], c)
	}
}

// TestSystemFonts packs whatever fonts the system has: CFF outlines,
// variable fonts, ligatures.
func TestSystemFonts(t *testing.T) {
	var files []string
	for _, dir := range []string{os.Getenv("FONTPACK_FONTS"), "/usr/share/fonts", "/Library/Fonts", `C:\Windows\Fonts`} {
		if dir == "" {
			continue
		}
		filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if e := strings.ToLower(filepath.Ext(path)); err == nil && !d.IsDir() && (e == ".ttf" || e == ".otf") {
				files = append(files, path)
			}
			return nil
		})
	}
	if len(files) == 0 {
		t.Skip("no fonts")
	}
	if testing.Short() || len(files) > 60 && os.Getenv("FONTPACK_FONTS") == "" {
		files = files[:min(len(files), 60)]
	}
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(f)
			if err != nil {
				t.Skip(err)
			}
			if _, err := font.ParseTTF(bytes.NewReader(data)); err != nil {
				t.Skip(err)
			}
			if !shapes(t, data) {
				t.Skip("can't be used unpacked either")
			}
			all, err := Pack(data, nil)
			if err != nil {
				t.Fatal(err)
			}
			same(t, data, all.Data, nil)
			c := latin(t)
			sub, err := Pack(data, c)
			if err != nil {
				if strings.Contains(err.Error(), "none of the characters") {
					return
				}
				t.Fatal(err)
			}
			if sub.Whole != "" {
				c = nil
			}
			same(t, data, sub.Data, c)
			t.Logf("%d KB, packed %d, latin %d %s", len(data)/1024, len(all.Data)/1024, len(sub.Data)/1024, sub.Whole)
		})
	}
}

func TestParseCharacters(t *testing.T) {
	c, err := ParseCharacters([]string{"greek", "U+E000-F8FF", "u+2713"})
	if err != nil {
		t.Fatal(err)
	}
	for r, want := range map[rune]bool{'α': true, 0xe123: true, 0x2713: true, 'a': false, 0x2714: false} {
		if c.Contains(r) != want {
			t.Errorf("Contains(%U) = %v", r, !want)
		}
	}
	for _, bad := range []string{"klingon", "E000", "U+", "U+20-10", "U+110000", ""} {
		if _, err := ParseCharacters([]string{bad}); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
}
