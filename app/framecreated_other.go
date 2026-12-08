//go:build !windows

package app

import "gioui.org/app"

// styleFrameEarly is Windows': other systems style the frame once the
// view exists, before it's drawn.
func (a *App) styleFrameEarly() {}

// clearUnderTitleBar is Windows', where DWM draws the caption buttons
// over the view's clear pixels.
func clearUnderTitleBar(*app.Window, bool) {}
