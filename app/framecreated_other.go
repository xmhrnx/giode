//go:build !windows

package app

// styleFrameEarly is Windows': other systems style the frame once the
// view exists, before it's drawn.
func (a *App) styleFrameEarly() {}
