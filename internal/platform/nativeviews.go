package platform

import "image"

// NativeRenderer commits positions after the window has completed layout.
type NativeRenderer interface {
	Begin(Host, image.Rectangle) func()
	Detach(Host)
}

// NativeViews stays nil unless an optional package installs a renderer.
var NativeViews NativeRenderer

// RegisterNativeViews is called at package initialization only.
func RegisterNativeViews(r NativeRenderer) {
	if NativeViews == nil {
		NativeViews = r
		return
	}
	NativeViews = renderers{NativeViews, r}
}

type renderers struct{ first, second NativeRenderer }

func (r renderers) Begin(h Host, area image.Rectangle) func() {
	first := r.first.Begin(h, area)
	second := r.second.Begin(h, area)
	return func() { second(); first() }
}
func (r renderers) Detach(h Host) { r.second.Detach(h); r.first.Detach(h) }
