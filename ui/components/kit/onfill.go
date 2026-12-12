package kit

import (
	"math"

	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// OnFill picks a label or icon color for a solid fill at layout time.
// Respect the palette's primary pair. For other opaque fills choose
// black or white by WCAG relative luminance.
func OnFill(fill properties.Color) properties.Color {
	if fill == "theme.primary" {
		return "theme.onprimary"
	}
	c := properties.CalcColor(fill)
	if c.A < 255 {
		return "theme.text"
	}
	linear := func(channel uint8) float64 {
		v := float64(channel) / 255
		if v <= .04045 {
			return v / 12.92
		}
		return math.Pow((v+.055)/1.055, 2.4)
	}
	y := .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
	if (y+.05)*(y+.05) > .05*1.05 {
		return "black"
	}
	return "white"
}
