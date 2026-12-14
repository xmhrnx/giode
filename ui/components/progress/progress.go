// Package progress provides a determinate progress bar.
package progress

import "github.com/xmhrnx/giode/v2/ui/styles"

// Progress is a stateless determinate progress bar. It expands to the
// available width and defaults to 8dp tall. Background is the track.
// BackgroundGradient paints over Color across the filled portion.
// Chain OnHover to add hover styles.
func Progress(value float32, st ...styles.Styles) *ProgressElement {
	var s styles.Styles
	if len(st) > 0 {
		s = st[0]
	}
	return &ProgressElement{value: value, st: s}
}
