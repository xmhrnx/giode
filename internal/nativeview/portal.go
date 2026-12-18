// Package nativeview connects the portal compositor to optional native
// child surfaces without making the UI package depend on a window driver.
package nativeview

import "image"

// BeforePortal records the surfaces already placed below the portal.
// The returned function receives its final bounds, excluding native
// children mounted by the portal itself.
var BeforePortal func() func(image.Rectangle)

// Observe adds a renderer for this layout pass. Snapshot each renderer
// before entering the portal so its own contents remain visible.
func Observe(begin func() func(image.Rectangle)) func() {
	previous := BeforePortal
	BeforePortal = begin
	if previous != nil {
		BeforePortal = func() func(image.Rectangle) {
			a, b := previous(), begin()
			if a == nil {
				return b
			}
			if b == nil {
				return a
			}
			return func(bounds image.Rectangle) { a(bounds); b(bounds) }
		}
	}
	return func() { BeforePortal = previous }
}
