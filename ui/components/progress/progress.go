// Package progress provides a determinate progress bar.
package progress

import "github.com/xmhrnx/giode/v2/ui/styles"

// Progress is a stateless determinate progress bar. It expands to the
// available width; the height defaults to 8px. Color is the fill and
// Background is the track. Chain OnHover to add hover styles.
func Progress(value float32, st ...styles.Styles) *ProgressElement {
	var s styles.Styles
	if len(st) > 0 {
		s = st[0]
	}
	return &ProgressElement{value: value, st: s}
}
