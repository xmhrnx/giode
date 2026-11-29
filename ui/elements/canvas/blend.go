package canvas

import (
	"image"
	"math"
)

// composite draws src over dst, both premultiplied, faded by opacity
// and blended by mode, as the W3C compositing spec defines blending:
//
//	co = cs·(1 - αb) + cb·(1 - αs) + αs·αb·B(Cb, Cs)
//	αo = αs + αb·(1 - αs)
func composite(dst, src *image.RGBA, mode BlendMode, opacity float32) {
	o := float64(opacity)
	for i := 0; i+3 < len(src.Pix) && i+3 < len(dst.Pix); i += 4 {
		as := float64(src.Pix[i+3]) / 255 * o
		if as == 0 {
			continue
		}
		ab := float64(dst.Pix[i+3]) / 255
		// Premultiplied, then unpremultiplied colors.
		var ps, pb, cs, cb [3]float64
		for c := range 3 {
			ps[c] = float64(src.Pix[i+c]) / 255 * o
			pb[c] = float64(dst.Pix[i+c]) / 255
			if as > 0 {
				cs[c] = min(ps[c]/as, 1)
			}
			if ab > 0 {
				cb[c] = min(pb[c]/ab, 1)
			}
		}
		mixed := blendColors(mode, cb, cs)
		ao := as + ab*(1-as)
		for c := range 3 {
			co := ps[c]*(1-ab) + pb[c]*(1-as) + as*ab*mixed[c]
			dst.Pix[i+c] = uint8(math.Round(min(max(co, 0), ao) * 255))
		}
		dst.Pix[i+3] = uint8(math.Round(ao * 255))
	}
}

// blendColors is B(Cb, Cs) for mode.
func blendColors(mode BlendMode, cb, cs [3]float64) [3]float64 {
	switch mode {
	case BlendHue:
		return setLum(setSat(cs, sat(cb)), lum(cb))
	case BlendSaturation:
		return setLum(setSat(cb, sat(cs)), lum(cb))
	case BlendColor:
		return setLum(cs, lum(cb))
	case BlendLuminosity:
		return setLum(cb, lum(cs))
	}
	var out [3]float64
	for c := range 3 {
		out[c] = blendChannel(mode, cb[c], cs[c])
	}
	return out
}

// blendChannel is a separable blend mode's B for one channel.
func blendChannel(mode BlendMode, b, s float64) float64 {
	switch mode {
	case BlendMultiply:
		return b * s
	case BlendScreen:
		return b + s - b*s
	case BlendOverlay:
		return blendChannel(BlendHardLight, s, b)
	case BlendDarken:
		return min(b, s)
	case BlendLighten:
		return max(b, s)
	case BlendColorDodge:
		switch {
		case b == 0:
			return 0
		case s >= 1:
			return 1
		}
		return min(1, b/(1-s))
	case BlendColorBurn:
		switch {
		case b >= 1:
			return 1
		case s <= 0:
			return 0
		}
		return 1 - min(1, (1-b)/s)
	case BlendHardLight:
		if s <= 0.5 {
			return b * 2 * s
		}
		return blendChannel(BlendScreen, b, 2*s-1)
	case BlendSoftLight:
		if s <= 0.5 {
			return b - (1-2*s)*b*(1-b)
		}
		d := math.Sqrt(b)
		if b <= 0.25 {
			d = ((16*b-12)*b + 4) * b
		}
		return b + (2*s-1)*(d-b)
	case BlendDifference:
		return math.Abs(b - s)
	case BlendExclusion:
		return b + s - 2*b*s
	}
	return s
}

func lum(c [3]float64) float64 { return 0.3*c[0] + 0.59*c[1] + 0.11*c[2] }

func clipColor(c [3]float64) [3]float64 {
	l := lum(c)
	n := min(c[0], c[1], c[2])
	x := max(c[0], c[1], c[2])
	for i := range c {
		if n < 0 {
			c[i] = l + (c[i]-l)*l/(l-n)
		}
		if x > 1 {
			c[i] = l + (c[i]-l)*(1-l)/(x-l)
		}
	}
	return c
}

func setLum(c [3]float64, l float64) [3]float64 {
	d := l - lum(c)
	return clipColor([3]float64{c[0] + d, c[1] + d, c[2] + d})
}

func sat(c [3]float64) float64 { return max(c[0], c[1], c[2]) - min(c[0], c[1], c[2]) }

func setSat(c [3]float64, s float64) [3]float64 {
	// The largest, middle and smallest channels.
	hi, mid, lo := 0, 1, 2
	if c[hi] < c[mid] {
		hi, mid = mid, hi
	}
	if c[mid] < c[lo] {
		mid, lo = lo, mid
	}
	if c[hi] < c[mid] {
		hi, mid = mid, hi
	}
	var out [3]float64
	if c[hi] > c[lo] {
		out[mid] = (c[mid] - c[lo]) * s / (c[hi] - c[lo])
		out[hi] = s
	}
	return out
}
