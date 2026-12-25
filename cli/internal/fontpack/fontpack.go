// Package fontpack makes the font files embedded in an app smaller: it
// keeps the characters asked for, drops what Gio doesn't use (hinting,
// glyph names, signatures) and compresses the rest as WOFF, which
// giode.RegisterFont takes like the original.
//
// Glyphs keep their numbers: dropped ones are left empty, which
// compresses to next to nothing and keeps the font's layout tables
// (kerning, ligatures, mark placement) valid as they are.
package fontpack

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"

	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/font/opentype/tables"
)

// Version is raised when Pack's results change, for caches of them.
const Version = "1"

// ErrCollection is returned for TTC files, which WOFF can't hold.
var ErrCollection = errors.New("font collections (.ttc) can't be packed; use the fonts' own files")

// unused are the tables text drawn as outlines has no use for.
var unused = []string{"DSIG", "FFTM", "LTSH", "PCLT", "VDMX", "cvar", "cvt ", "fpgm", "gasp", "hdmx", "prep"}

// whole are the tables naming glyphs in ways subset doesn't follow.
var whole = []string{"CBDT", "COLR", "EBDT", "MATH", "SVG ", "morx", "sbix"}

// Result is a packed font.
type Result struct {
	Data []byte
	// Whole says why all characters were kept though fewer were asked
	// for; empty otherwise.
	Whole string
}

// Pack packs a TTF, OTF or WOFF file, keeping chars, or every character
// when chars is empty.
func Pack(data []byte, chars Characters) (res Result, err error) {
	defer func() {
		// The font parser panics on some damaged files.
		if r := recover(); r != nil {
			res, err = Result{}, fmt.Errorf("damaged font: %v", r)
		}
	}()
	if bytes.HasPrefix(data, []byte("ttcf")) {
		return res, ErrCollection
	}
	if bytes.HasPrefix(data, []byte("wOF2")) {
		return res, errors.New("WOFF2 isn't supported; use the TTF or OTF file")
	}
	ld, err := ot.NewLoader(bytes.NewReader(data))
	if err != nil {
		return res, err
	}
	f, err := font.NewFont(ld)
	if err != nil {
		return res, err
	}
	p := &packer{tables: map[string][]byte{}}
	for _, tag := range ld.Tables() {
		if p.tables[tag.String()], err = ld.RawTable(tag); err != nil {
			return res, fmt.Errorf("table %s: %w", tag, err)
		}
	}
	for _, t := range unused {
		delete(p.tables, t)
	}
	if post := p.tables["post"]; len(post) >= 32 {
		// Version 3: no glyph names.
		p.tables["post"] = append([]byte{0, 3, 0, 0}, post[4:32]...)
	}
	maxp := p.tables["maxp"]
	if len(maxp) < 6 {
		return res, errors.New("bad maxp table")
	}
	p.glyphs = int(binary.BigEndian.Uint16(maxp[4:]))

	var keep []bool
	if len(chars) > 0 {
		if res.Whole = p.whole(); res.Whole == "" {
			keep, err = p.subset(f, chars)
			if errors.Is(err, errGSUB) {
				keep, res.Whole = nil, "its substitution table can't be read"
				p.tables["cmap"], err = ld.RawTable(ot.MustNewTag("cmap"))
			}
			if err != nil {
				return res, err
			}
		}
	}
	if err := p.outlines(keep); err != nil {
		return res, err
	}
	res.Data, err = woff(uint32(ld.Type), p.tables)
	return res, err
}

type packer struct {
	tables map[string][]byte
	glyphs int
}

// whole returns why the font can't be subset, or "".
func (p *packer) whole() string {
	for _, t := range whole {
		if p.tables[t] != nil {
			switch t {
			case "MATH":
				return "it's a math font"
			case "morx":
				return "it has Apple's layout tables"
			}
			return "it has color or bitmap glyphs"
		}
	}
	cmap := p.tables["cmap"]
	if len(cmap) < 4 {
		return "it has no character map"
	}
	for i := range int(binary.BigEndian.Uint16(cmap[2:])) {
		if rec := 4 + 8*i; rec+8 <= len(cmap) {
			platform, encoding := binary.BigEndian.Uint16(cmap[rec:]), binary.BigEndian.Uint16(cmap[rec+2:])
			if platform == 0 || platform == 3 && encoding != 0 {
				return ""
			}
		}
	}
	return "it's a symbol font without Unicode characters"
}

// subset reduces the character map to chars and returns the glyphs
// they can show as.
func (p *packer) subset(f *font.Font, chars Characters) ([]bool, error) {
	type mapping struct{ r, g uint32 }
	var maps []mapping
	keep := make([]bool, p.glyphs)
	if p.glyphs > 0 {
		keep[0] = true
	}
	shown := false
	for it := f.Cmap.Iter(); it.Next(); {
		r, _ := it.Char()
		// What text gets, should the map have r twice.
		g, _ := f.Cmap.Lookup(r)
		if int(g) >= p.glyphs || g == 0 || !chars.Contains(r) && !always.Contains(r) {
			continue
		}
		shown = shown || !always.Contains(r)
		keep[g] = true
		maps = append(maps, mapping{uint32(r), uint32(g)})
	}
	if !shown {
		return nil, errors.New("it has none of the characters in fonts.characters; add its own (an icon font's are usually U+E000-F8FF)")
	}
	slices.SortFunc(maps, func(a, b mapping) int { return int(a.r) - int(b.r) })
	maps = slices.CompactFunc(maps, func(a, b mapping) bool { return a.r == b.r })

	// One format 12 subtable, for all of Unicode.
	var groups []byte
	n := 0
	for i := 0; i < len(maps); {
		j := i + 1
		for j < len(maps) && maps[j].r-maps[i].r == uint32(j-i) && maps[j].g == maps[i].g+uint32(j-i) {
			j++
		}
		groups = binary.BigEndian.AppendUint32(groups, maps[i].r)
		groups = binary.BigEndian.AppendUint32(groups, maps[j-1].r)
		groups = binary.BigEndian.AppendUint32(groups, maps[i].g)
		n++
		i = j
	}
	cmap := []byte{0, 0, 0, 1, 0, 3, 0, 10, 0, 0, 0, 12, 0, 12, 0, 0}
	cmap = binary.BigEndian.AppendUint32(cmap, uint32(16+len(groups)))
	cmap = binary.BigEndian.AppendUint32(cmap, 0)
	cmap = binary.BigEndian.AppendUint32(cmap, uint32(n))
	p.tables["cmap"] = append(cmap, groups...)

	return keep, p.substitutes(keep)
}

var errGSUB = errors.New("GSUB")

// substitutes adds the glyphs those in keep can be replaced with, as in
// ligatures. It takes every lookup, whatever feature uses it and in
// whatever context.
func (p *packer) substitutes(keep []bool) error {
	gsub := p.tables["GSUB"]
	if gsub == nil {
		return nil
	}
	layout, _, err := tables.ParseLayout(gsub)
	if err != nil {
		return fmt.Errorf("%w: %w", errGSUB, err)
	}
	var lookups []tables.GSUBLookup
	for _, l := range layout.LookupList.Lookups {
		subs, err := l.AsGSUBLookups()
		if err != nil {
			return fmt.Errorf("%w: %w", errGSUB, err)
		}
		for _, s := range subs {
			if ext, ok := s.(tables.ExtensionSubs); ok {
				if s, err = ext.Resolve(); err != nil {
					return fmt.Errorf("%w: %w", errGSUB, err)
				}
			}
			lookups = append(lookups, s)
		}
	}
	has := func(g tables.GlyphID) bool { return int(g) < len(keep) && keep[g] }
	for changed := true; changed; {
		changed = false
		add := func(gs ...tables.GlyphID) {
			for _, g := range gs {
				if int(g) < len(keep) && !keep[g] {
					keep[g], changed = true, true
				}
			}
		}
		for _, l := range lookups {
			switch l.(type) {
			case tables.ContextualSubs, tables.ChainedContextualSubs:
				continue // they only apply other lookups
			}
			for g := range keep {
				if !keep[g] {
					continue
				}
				i, ok := l.Cov().Index(tables.GlyphID(g))
				if !ok {
					continue
				}
				switch l := l.(type) {
				case tables.SingleSubs:
					switch d := l.Data.(type) {
					case tables.SingleSubstData1:
						add(tables.GlyphID(uint16(g) + uint16(d.DeltaGlyphID)))
					case tables.SingleSubstData2:
						if i < len(d.SubstituteGlyphIDs) {
							add(d.SubstituteGlyphIDs[i])
						}
					}
				case tables.MultipleSubs:
					if i < len(l.Sequences) {
						add(l.Sequences[i].SubstituteGlyphIDs...)
					}
				case tables.AlternateSubs:
					if i < len(l.AlternateSets) {
						add(l.AlternateSets[i].AlternateGlyphIDs...)
					}
				case tables.LigatureSubs:
					if i < len(l.LigatureSets) {
						for _, lig := range l.LigatureSets[i].Ligatures {
							if !slices.ContainsFunc(lig.ComponentGlyphIDs, func(g tables.GlyphID) bool { return !has(g) }) {
								add(lig.LigatureGlyph)
							}
						}
					}
				case tables.ReverseChainSingleSubs:
					if i < len(l.SubstituteGlyphIDs) {
						add(l.SubstituteGlyphIDs[i])
					}
				}
			}
		}
	}
	return nil
}

// woff writes the tables as a WOFF file.
func woff(flavor uint32, tabs map[string][]byte) ([]byte, error) {
	var tags []string
	for t := range tabs {
		tags = append(tags, t)
	}
	slices.Sort(tags)
	const header, entry = 44, 20
	be := binary.BigEndian
	dir := make([]byte, header+entry*len(tags))
	sfnt := 12 + 16*len(tags)
	var body []byte
	for i, t := range tags {
		raw := tabs[t]
		sfnt += (len(raw) + 3) &^ 3
		var z bytes.Buffer
		w, err := zlib.NewWriterLevel(&z, zlib.BestCompression)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(raw); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		stored := raw
		if z.Len() < len(raw) {
			stored = z.Bytes()
		}
		e := dir[header+entry*i:]
		copy(e, t)
		be.PutUint32(e[4:], uint32(len(dir)+len(body)))
		be.PutUint32(e[8:], uint32(len(stored)))
		be.PutUint32(e[12:], uint32(len(raw)))
		be.PutUint32(e[16:], checksum(raw))
		body = append(body, stored...)
		for len(body)%4 != 0 {
			body = append(body, 0)
		}
	}
	copy(dir, "wOFF")
	be.PutUint32(dir[4:], flavor)
	be.PutUint32(dir[8:], uint32(len(dir)+len(body)))
	be.PutUint16(dir[12:], uint16(len(tags)))
	be.PutUint32(dir[16:], uint32(sfnt))
	be.PutUint16(dir[20:], 1)
	return append(dir, body...), nil
}

func checksum(b []byte) uint32 {
	var sum uint32
	for ; len(b) >= 4; b = b[4:] {
		sum += binary.BigEndian.Uint32(b)
	}
	var last [4]byte
	copy(last[:], b)
	return sum + binary.BigEndian.Uint32(last[:])
}
