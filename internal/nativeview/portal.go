// Package nativeview connects the portal compositor to optional native
// child surfaces without making the UI package depend on a window driver.
package nativeview

import "image"

// BeforePortal records the surfaces already placed below the portal.
// The returned function receives its final bounds, excluding native
// children mounted by the portal itself.
var BeforePortal func() func(image.Rectangle)
