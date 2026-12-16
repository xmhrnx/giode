package platform

import "image"

// NativeViews is installed by the optional native child view package.
// Begin runs before layout. Its returned function commits final positions
// after flex and scrolling containers have placed their children.
var NativeViews interface {
	Begin(Host, image.Rectangle) func()
	Detach(Host)
}
