package fontpack

import (
	"encoding/binary"
	"errors"
	"fmt"
)

var be = binary.BigEndian

// outlines empties the glyphs not in keep (nil for all) and removes
// TrueType instructions.
func (p *packer) outlines(keep []bool) error {
	switch {
	case p.tables["glyf"] != nil:
		if err := p.glyf(keep); err != nil {
			return fmt.Errorf("glyf: %w", err)
		}
		if keep == nil {
			return nil
		}
		if gvar := p.tables["gvar"]; gvar != nil {
			out, err := packGvar(gvar, keep)
			if err != nil {
				return fmt.Errorf("gvar: %w", err)
			}
			p.tables["gvar"] = out
		}
	case keep == nil:
		return nil
	case p.tables["CFF "] != nil:
		if err := emptyCharstrings(p.tables["CFF "], keep, false); err != nil {
			return fmt.Errorf("CFF: %w", err)
		}
	case p.tables["CFF2"] != nil:
		if err := emptyCharstrings(p.tables["CFF2"], keep, true); err != nil {
			return fmt.Errorf("CFF2: %w", err)
		}
	}
	// Dropped glyphs' metrics aren't read, and compress better as zeros.
	if hhea, hmtx := p.tables["hhea"], p.tables["hmtx"]; len(hhea) >= 36 {
		long := int(be.Uint16(hhea[34:]))
		for g, k := range keep {
			at, size := 4*g, 4
			if g == long-1 {
				continue // its advance is every later glyph's too
			}
			if g >= long {
				at, size = 4*long+2*(g-long), 2
			}
			if !k && at+size <= len(hmtx) {
				clear(hmtx[at : at+size])
			}
		}
	}
	return nil
}

var errShort = errors.New("cut short")

// glyf rewrites the glyf and loca tables. It adds the parts of composite
// glyphs to keep.
func (p *packer) glyf(keep []bool) error {
	glyf, loca, head := p.tables["glyf"], p.tables["loca"], p.tables["head"]
	if len(head) < 54 {
		return errors.New("bad head table")
	}
	long := be.Uint16(head[50:]) != 0
	size := 2
	if long {
		size = 4
	}
	if len(loca) < size*(p.glyphs+1) {
		return errors.New("bad loca table")
	}
	at := func(g int) int {
		if long {
			return int(be.Uint32(loca[4*g:]))
		}
		return 2 * int(be.Uint16(loca[2*g:]))
	}
	glyph := func(g int) ([]byte, error) {
		from, to := at(g), at(g+1)
		if from > to || to > len(glyf) {
			return nil, errShort
		}
		return glyf[from:to], nil
	}
	if keep != nil {
		var parts func(g int) error
		parts = func(g int) error {
			b, err := glyph(g)
			if err != nil {
				return err
			}
			_, err = eachPart(b, func(part int, _ []byte) error {
				if part < len(keep) && !keep[part] {
					keep[part] = true
					return parts(part)
				}
				return nil
			})
			return err
		}
		for g, k := range append([]bool(nil), keep...) {
			if k {
				if err := parts(g); err != nil {
					return err
				}
			}
		}
	}
	out := make([]byte, 0, len(glyf))
	index := make([]byte, size*(p.glyphs+1))
	for g := range p.glyphs + 1 {
		if long {
			be.PutUint32(index[4*g:], uint32(len(out)))
		} else {
			be.PutUint16(index[2*g:], uint16(len(out)/2))
		}
		if g == p.glyphs || keep != nil && !keep[g] {
			continue
		}
		b, err := glyph(g)
		if err != nil {
			return err
		}
		if b, err = unhinted(b); err != nil {
			return fmt.Errorf("glyph %d: %w", g, err)
		}
		out = append(out, b...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
		// Padding can only outgrow a short index in a font that nearly
		// filled it; use a long one there.
		if !long && len(out) > 0x1fffe {
			return p.longLoca(keep)
		}
	}
	p.tables["glyf"], p.tables["loca"] = out, index
	return nil
}

// longLoca widens the loca table to 32 bits and packs again.
func (p *packer) longLoca(keep []bool) error {
	loca := p.tables["loca"]
	wide := make([]byte, 4*(p.glyphs+1))
	for g := range p.glyphs + 1 {
		be.PutUint32(wide[4*g:], 2*uint32(be.Uint16(loca[2*g:])))
	}
	p.tables["loca"] = wide
	be.PutUint16(p.tables["head"][50:], 1)
	return p.glyf(keep)
}

// eachPart calls f with the glyph and the flags of each part of a
// composite glyph, and returns where the parts end; 0 for a simple one.
func eachPart(b []byte, f func(glyph int, flags []byte) error) (int, error) {
	const (
		words, scale, more, xyScale, twoByTwo = 1, 8, 0x20, 0x40, 0x80
	)
	if len(b) < 10 || int16(be.Uint16(b)) >= 0 {
		return 0, nil
	}
	for i := 10; ; {
		if i+4 > len(b) {
			return 0, errShort
		}
		flags := be.Uint16(b[i:])
		if err := f(int(be.Uint16(b[i+2:])), b[i:i+2]); err != nil {
			return 0, err
		}
		i += 6
		if flags&words != 0 {
			i += 2
		}
		switch {
		case flags&scale != 0:
			i += 2
		case flags&xyScale != 0:
			i += 4
		case flags&twoByTwo != 0:
			i += 8
		}
		if i > len(b) {
			return 0, errShort
		}
		if flags&more == 0 {
			return i, nil
		}
	}
}

// unhinted returns a copy of a glyph without its instructions.
func unhinted(b []byte) ([]byte, error) {
	if len(b) == 0 {
		return nil, nil
	}
	if len(b) < 10 {
		return nil, errShort
	}
	b = append([]byte(nil), b...)
	n := int(int16(be.Uint16(b)))
	if n < 0 {
		const instructions = 0x100
		end, err := eachPart(b, func(_ int, flags []byte) error {
			be.PutUint16(flags, be.Uint16(flags)&^instructions)
			return nil
		})
		return b[:end], err
	}
	i := 10 + 2*n
	if i+2 > len(b) {
		if n == 0 {
			return b, nil // no contours, and nothing after the header
		}
		return nil, errShort
	}
	count := int(be.Uint16(b[i:]))
	if i+2+count > len(b) {
		return nil, errShort
	}
	be.PutUint16(b[i:], 0)
	return append(b[:i+2], b[i+2+count:]...), nil
}

// packGvar drops the variations of glyphs not in keep.
func packGvar(b []byte, keep []bool) ([]byte, error) {
	if len(b) < 20 {
		return nil, errShort
	}
	axes, shared := int(be.Uint16(b[4:])), int(be.Uint16(b[6:]))
	sharedAt, glyphs := int(be.Uint32(b[8:])), int(be.Uint16(b[12:]))
	long, dataAt := be.Uint16(b[14:])&1 != 0, int(be.Uint32(b[16:]))
	size := 2
	if long {
		size = 4
	}
	index := size * (glyphs + 1)
	if len(b) < 20+index || glyphs != len(keep) || sharedAt+2*axes*shared > len(b) || dataAt > len(b) {
		return nil, errShort
	}
	at := func(g int) int {
		if long {
			return dataAt + int(be.Uint32(b[20+4*g:]))
		}
		return dataAt + 2*int(be.Uint16(b[20+2*g:]))
	}
	out := append([]byte(nil), b[:20+index]...)
	be.PutUint32(out[8:], uint32(len(out)))
	out = append(out, b[sharedAt:sharedAt+2*axes*shared]...)
	start := len(out)
	be.PutUint32(out[16:], uint32(start))
	for g := range glyphs + 1 {
		if n := len(out) - start; long {
			be.PutUint32(out[20+4*g:], uint32(n))
		} else {
			be.PutUint16(out[20+2*g:], uint16(n/2))
		}
		if g == glyphs || !keep[g] {
			continue
		}
		from, to := at(g), at(g+1)
		if from > to || to > len(b) {
			return nil, errShort
		}
		out = append(out, b[from:to]...)
	}
	return out, nil
}

// emptyCharstrings empties the CFF outlines of glyphs not in keep, in
// place: the rest move together, with zeros after them, so nothing else
// in the table moves.
func emptyCharstrings(b []byte, keep []bool, cff2 bool) error {
	if len(b) < 5 {
		return errShort
	}
	var top []byte
	countSize := 2
	if cff2 {
		countSize = 4
		from, n := int(b[2]), int(be.Uint16(b[3:]))
		if from+n > len(b) {
			return errShort
		}
		top = b[from : from+n]
	} else {
		names, err := readIndex(b, int(b[2]), 2)
		if err != nil {
			return err
		}
		tops, err := readIndex(b, names.end, 2)
		if err != nil {
			return err
		}
		if tops.count != 1 {
			return errors.New("not one font")
		}
		top = b[tops.at(0):tops.at(1)]
	}
	start, err := charstrings(top)
	if err != nil {
		return err
	}
	x, err := readIndex(b, start, countSize)
	if err != nil {
		return err
	}
	if x.count != len(keep) {
		return errors.New("glyph counts differ")
	}
	to := x.at(0)
	from := to
	for g, k := range keep {
		next := x.at(g + 1)
		switch {
		case k:
			to += copy(b[to:], b[from:next])
		case next > from && !cff2:
			b[to] = 14 // endchar
			to++
		}
		x.set(g+1, to)
		from = next
	}
	clear(b[to:x.end])
	return nil
}

// cffIndex is an INDEX in a CFF table.
type cffIndex struct {
	b                           []byte
	count, size, offsets, data0 int
	end                         int
}

func readIndex(b []byte, start, countSize int) (cffIndex, error) {
	x := cffIndex{b: b}
	if start < 0 || start+countSize > len(b) {
		return x, errShort
	}
	for _, c := range b[start : start+countSize] {
		x.count = x.count<<8 | int(c)
	}
	if x.count == 0 {
		x.end = start + countSize
		return x, nil
	}
	x.offsets = start + countSize + 1
	if x.offsets > len(b) {
		return x, errShort
	}
	x.size = int(b[x.offsets-1])
	if x.size < 1 || x.size > 4 || x.count > len(b) {
		return x, errors.New("bad INDEX")
	}
	x.data0 = x.offsets + x.size*(x.count+1) - 1
	if x.data0+1 > len(b) {
		return x, errShort
	}
	prev := x.data0 + 1
	for i := range x.count + 1 {
		if at := x.at(i); at < prev || at > len(b) {
			return x, errors.New("bad INDEX")
		} else {
			prev = at
		}
	}
	x.end = prev
	return x, nil
}

func (x cffIndex) at(i int) int {
	v := 0
	for _, c := range x.b[x.offsets+x.size*i:][:x.size] {
		v = v<<8 | int(c)
	}
	return x.data0 + v
}

func (x cffIndex) set(i, at int) {
	v := at - x.data0
	for j := x.size - 1; j >= 0; j-- {
		x.b[x.offsets+x.size*i+j] = byte(v)
		v >>= 8
	}
}

// charstrings finds the CharStrings offset in a top DICT.
func charstrings(d []byte) (int, error) {
	last := 0
	for i := 0; i < len(d); {
		c := d[i]
		n := 1
		switch {
		case c == 17:
			return last, nil
		case c == 12:
			n = 2
		case c == 28:
			n = 3
		case c == 29:
			n = 5
		case c == 30: // a real number, up to an 0xf nibble
			for i+n < len(d) && d[i+n]&0xf != 0xf && d[i+n]>>4 != 0xf {
				n++
			}
			n++
		case c >= 247 && c <= 254:
			n = 2
		}
		if i+n > len(d) {
			return 0, errShort
		}
		switch {
		case c == 28:
			last = int(int16(be.Uint16(d[i+1:])))
		case c == 29:
			last = int(int32(be.Uint32(d[i+1:])))
		case c >= 32 && c <= 246:
			last = int(c) - 139
		case c >= 247 && c <= 250:
			last = (int(c)-247)*256 + int(d[i+1]) + 108
		}
		i += n
	}
	return 0, errors.New("no outlines")
}
