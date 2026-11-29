package kit

import "github.com/xmhrnx/giode/ui/styles/properties"

// Hovered returns the hover highlight of c: slightly lighter.
func Hovered(c properties.Color) properties.Color {
	return Scale(c, 1.15)
}
