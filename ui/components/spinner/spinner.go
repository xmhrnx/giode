// Package spinner provides an indeterminate circular loading
// indicator.
package spinner

import "github.com/xmhrnx/giode/v2/ui/styles"

// Spinner is a stateless animated loading indicator. Color sets the
// arc color and Width/Height the size (default 32px). Chain OnHover
// to add hover styles.
func Spinner(st ...styles.Styles) *SpinnerElement {
	var s styles.Styles
	if len(st) > 0 {
		s = st[0]
	}
	return &SpinnerElement{st: s}
}
