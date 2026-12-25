// Package fonts holds the text shaper shared by all Giode elements.
//
// Text uses the Go fonts unless the app registers its own (Register,
// RegisterFont); characters a font lacks fall back to the system's
// fonts where the platform has them. Apps built without the Go fonts
// (fonts.go = false in giode.toml) use the system's by default.
package fonts

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/text"

	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

var (
	shaper atomic.Pointer[text.Shaper]
	// shaped counts the bytes of text shaped since the shaper was made.
	shaped atomic.Int64

	mu         sync.Mutex
	collection []font.FontFace
)

// Register replaces the font collection used to shape text.
func Register(faces []font.FontFace) {
	mu.Lock()
	replaced = true
	mu.Unlock()
	register(faces, nil)
}

// replaced is set once Register replaced the Go fonts.
var replaced bool

// register replaces the collection, and the RegisterFont aliases with
// as.
func register(faces []font.FontFace, as []alias) {
	mu.Lock()
	collection, aliases = faces, as
	fallbacks = nil
	familyLists = nil
	mu.Unlock()
	shaper.Store(text.NewShaper(text.WithCollection(faces)))
	shaped.Store(0)
}

// Collection returns the registered font collection, in the order the
// shaper loaded it.
func Collection() []font.FontFace {
	mu.Lock()
	defer mu.Unlock()
	return collection
}

// Shaped records that n bytes of text were laid out with the shaper, for
// Refresh.
func Shaped(n int) {
	shaped.Add(int64(n))
}

// Refresh replaces the shaper with a fresh one over the same fonts once
// more than limit bytes of text were shaped with it, and reports whether
// it did. Gio's shaper keeps the last thousand paragraphs it laid out,
// however long - in a long chat, a hundred megabytes and more, kept
// after the chat is gone - and Giode keeps its own cache of laid out
// text, so letting Gio's go costs little: a new shaper over loaded
// fonts takes well under a millisecond. Call it between frames: text
// laid out from then on uses the new shaper.
func Refresh(limit int) bool {
	if shaped.Load() <= int64(limit) {
		return false
	}
	mu.Lock()
	faces := collection
	mu.Unlock()
	if shaper.Load() == nil {
		return false
	}
	shaper.Store(text.NewShaper(text.WithCollection(faces)))
	shaped.Store(0)
	return true
}

// UseGofont uses the Go fonts, embedded in the binary, for text. They're
// the default; call it to go back to them after Register.
func UseGofont() {
	mu.Lock()
	replaced = false
	mu.Unlock()
	register(defaultCollection(), nil)
}

// Shaper returns the text shaper. With no fonts registered it loads the
// Go fonts, so text shows without any setup.
func Shaper() *text.Shaper {
	if s := shaper.Load(); s != nil {
		return s
	}
	defaultFonts.Do(func() {
		if shaper.Load() == nil {
			UseGofont()
		}
	})
	return shaper.Load()
}

// defaultFonts loads the Go fonts once when text is shaped before any
// fonts were registered.
var defaultFonts sync.Once

// File is a font file to register with RegisterFont: the TTF, OTF,
// TTC or WOFF (not WOFF2) data, and the family, weight and style Styles select it by
// (FontFamily, FontWeight, FontStyle "italic").
type File struct {
	Family string
	// Weight is a CSS weight name or number ("bold", "600"); empty
	// is normal.
	Weight properties.FontWeight
	Italic bool
	Data   []byte
}

// RegisterFont adds font files to the fonts used to shape text, beside
// any registered before, or beside the default Go fonts, which text in
// families you don't register falls back to:
//
//	//go:embed fonts/Inter-Regular.ttf
//	var interRegular []byte
//	//go:embed fonts/Inter-Bold.ttf
//	var interBold []byte
//
//	fonts.RegisterFont(
//		fonts.File{Family: "Inter", Data: interRegular},
//		fonts.File{Family: "Inter", Weight: "bold", Data: interBold},
//	)
//
// Text styled FontFamily: "Inter" then uses them, with the closest
// registered weight and style. The family, weight and style given here
// are what Styles select a file by, whatever the file itself says. A
// collection (TTC) registers all its faces.
func RegisterFont(files ...File) error {
	faces := append([]font.FontFace(nil), Collection()...)
	if shaper.Load() == nil {
		// Beside the default Go fonts.
		faces = defaultCollection()
	}
	var added []alias
	for _, f := range files {
		parsed, err := opentype.ParseCollection(f.Data)
		if err != nil {
			return fmt.Errorf("giode: font %q: %w", f.Family, err)
		}
		style := font.Regular
		if f.Italic {
			style = font.Italic
		}
		for _, face := range parsed {
			// The face keeps the family and weight its file gives: Gio
			// resolves a face renamed to another family to a copy of
			// it, numbered apart from the registered fonts and drawn
			// as shapes. Text asks for it by the name given here, which
			// Resolve maps to the file's own.
			added = append(added, alias{
				family: font.Typeface(f.Family), weight: f.Weight.Weight(), style: style,
				font: face.Font,
			})
			faces = append(faces, face)
		}
	}
	mu.Lock()
	as := append(append([]alias(nil), aliases...), added...)
	mu.Unlock()
	register(faces, as)
	return nil
}

// alias is a face registered with RegisterFont: the family, weight and
// style text asks for it by, and the face's own.
type alias struct {
	family font.Typeface
	weight font.Weight
	style  font.Style
	font   font.Font
}

var aliases []alias

// defaultFamily is the family text without a FontFamily uses; empty
// for the first registered face (the Go fonts' by default).
var defaultFamily font.Typeface

// SetDefaultFont makes family the font of all text that doesn't set a
// FontFamily - Giode's own components included (title bars, buttons,
// text fields, menus, toasts) - in place of the Go fonts. Register the
// family's files first (RegisterFont); "" goes back to the Go fonts.
// Call it before the window opens: text laid out from then on uses it.
func SetDefaultFont(family string) {
	mu.Lock()
	defaultFamily = font.Typeface(family)
	faces, as := collection, aliases
	fallbacks = nil
	familyLists = nil
	mu.Unlock()
	if faces != nil {
		// A fresh shaper drops text laid out in the old default.
		register(faces, as)
	}
}

// DefaultFont returns the family SetDefaultFont set.
func DefaultFont() string {
	mu.Lock()
	defer mu.Unlock()
	return string(defaultFamily)
}

// Resolve maps f, as text styles ask for it, to a face registered with
// RegisterFont under that family: the one with the same style and the
// closest weight (the heavier on a tie). No family means the default
// (SetDefaultFont). A family registered no other way is returned as
// is, for the shaper to match.
func Resolve(f font.Font) font.Font {
	mu.Lock()
	defer mu.Unlock()
	if f.Typeface == "" {
		f.Typeface = defaultFamily
	}
	if !goFonts && f.Typeface == goMono && !registered(goMono) {
		f.Typeface = "monospace"
	}
	best, found := alias{}, false
	score := func(a alias) int {
		d := int(a.weight) - int(f.Weight)
		if d < 0 {
			d = -d*2 + 1 // a lighter face loses a tie
		} else {
			d *= 2
		}
		if a.style != f.Style {
			d += 10000
		}
		return d
	}
	for _, a := range aliases {
		if a.family != f.Typeface {
			continue
		}
		if !found || score(a) < score(best) {
			best, found = a, true
		}
	}
	if found {
		f = best.font
	}
	return withFallbacks(f)
}

// goMono is the family Giode's components show code in.
const goMono = "Go Mono"

// registered reports whether the app registered family. The caller holds
// mu.
func registered(family font.Typeface) bool {
	return slices.ContainsFunc(aliases, func(a alias) bool { return a.family == family }) ||
		slices.ContainsFunc(collection, func(c font.FontFace) bool { return c.Font.Typeface == family })
}

// fallbacks is the app's registered families after its default, quoted
// for Gio's family lists; built when first needed after the fonts
// change.
var fallbacks []string

// Only the primary family affects the list, not the weight or style.
// Resolve holds mu. Bound the keys because family names can come from
// arbitrary document text.
var familyLists map[font.Typeface]font.Typeface

const maxFamilyLists = 32

// withFallbacks follows f's family with the app's other registered
// families, so a character f lacks comes from the app's own fonts - the
// default first, at the weight and style asked for - before the
// system's: Gio tries the families of a list in order before its system
// substitutes, which can be a heavier face of another font. With no
// family, Gio uses the registered ones already. The caller holds mu.
func withFallbacks(f font.Font) font.Font {
	if fallbacks == nil {
		fallbacks = []string{}
		familyLists = make(map[font.Typeface]font.Typeface)
		seen := map[font.Typeface]bool{}
		add := func(t font.Typeface) {
			if t != "" && !seen[t] {
				seen[t] = true
				fallbacks = append(fallbacks, quoteFamily(string(t)))
			}
		}
		// The default family's own name (an alias resolves to its
		// file's).
		def := defaultFamily
		for _, a := range aliases {
			if a.family == def {
				def = a.font.Typeface
				break
			}
		}
		add(def)
		for _, c := range collection {
			add(c.Font.Typeface)
		}
		if len(fallbacks) == 0 {
			// No fonts at all: the system's, before its emoji.
			add("sans-serif")
		}
	}
	if list, ok := familyLists[f.Typeface]; ok {
		f.Typeface = list
		return f
	}

	var list strings.Builder
	add := func(name string) {
		if list.Len() != 0 {
			list.WriteString(", ")
		}
		list.WriteString(name)
	}
	primary := ""
	if f.Typeface != "" {
		primary = quoteFamily(string(f.Typeface))
		add(primary)
	}
	for _, fb := range fallbacks {
		if fb != primary {
			add(fb)
		}
	}
	// Gio's own system fallback doesn't reach the color emoji fonts.
	for _, e := range emojiFamilies {
		add(e)
	}
	resolved := font.Typeface(list.String())
	if len(f.Typeface) <= 256 {
		if len(familyLists) == maxFamilyLists {
			clear(familyLists)
		}
		// Don't retain a whole source document through a substring.
		familyLists[font.Typeface(strings.Clone(string(f.Typeface)))] = resolved
	}
	f.Typeface = resolved
	return f
}

// emojiFamilies are the color emoji fonts of Android and Linux, Apple
// systems, Windows and the common Linux alternatives.
var emojiFamilies = []string{"Noto Color Emoji", "Apple Color Emoji", "Segoe UI Emoji", "Twemoji", "JoyPixels"}

// quoteFamily quotes a family name for a Gio family list.
func quoteFamily(s string) string {
	if strings.HasPrefix(s, `"`) || strings.Contains(s, ",") {
		return s
	}
	return `"` + s + `"`
}

// Primary returns the first family of f's family list: the one Resolve
// was asked for.
func Primary(f font.Font) string {
	s := string(f.Typeface)
	if i := strings.Index(s, ","); i >= 0 {
		s = s[:i]
	}
	return strings.Trim(strings.TrimSpace(s), `"`)
}

// ForText resolves f (as Resolve) for text s. System fonts that text
// in another script falls back to often come in regular and bold only,
// and Gio finds none of them for the weights between - medium,
// semibold - drawing the text as empty boxes. While text uses the Go
// fonts, whose Latin, Greek and Cyrillic don't need a fallback, text
// with characters past them gets the nearest of regular and bold. So
// does all text in apps with no fonts at all.
func ForText(f font.Font, s string) font.Font {
	if w := f.Weight; w != font.Normal && w != font.Bold && f.Typeface == "" && usingGoFonts() && (needsFallback(s) || !goFonts && len(Collection()) == 0) {
		if w >= font.SemiBold {
			f.Weight = font.Bold
		} else {
			f.Weight = font.Normal
		}
	}
	return Resolve(f)
}

// usingGoFonts reports whether text uses the Go fonts: no default
// family set and no collection registered in their place.
func usingGoFonts() bool {
	mu.Lock()
	defer mu.Unlock()
	return defaultFamily == "" && !replaced
}

// needsFallback reports whether s has characters the Go fonts lack:
// anything from Hebrew (U+0590) on, symbols and emoji aside.
func needsFallback(s string) bool {
	for _, r := range s {
		if r >= 0x0590 && r < 0x2000 || r >= 0x2E80 && r < 0xFE00 || r >= 0xFE70 && r < 0xFF00 {
			return true
		}
	}
	return false
}
