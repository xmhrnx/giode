//go:build !js && !android && !ios

package uitest

import (
	"image"

	"gioui.org/gpu/headless"
)

// Screenshot renders the last frame into a headless Gio window.
func (h *Harness) Screenshot() (*image.RGBA, error) {
	w, err := headless.NewWindow(h.Size.X, h.Size.Y)
	if err != nil {
		return nil, err
	}
	defer w.Release()
	if err = w.Frame(&h.ops); err != nil {
		return nil, err
	}
	im := image.NewRGBA(image.Rectangle{Max: h.Size})
	return im, w.Screenshot(im)
}
