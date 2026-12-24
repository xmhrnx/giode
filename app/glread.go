package app

import (
	"image"
	"math"

	"github.com/xmhrnx/giode/v2/internal/platform/gl"
)

// readFramebuffer reads an OpenGL target's pixels into an image, top
// row first. It runs on the render thread with the context current.
func readFramebuffer(t GPUTarget) *image.RGBA {
	w, h := t.Size.X, t.Size.Y
	if t.API != GPUOpenGL || w <= 0 || h <= 0 {
		return nil
	}
	if t.HDR {
		buf := make([]float32, w*h*4)
		if !gl.ReadPixelsFloat(t.Framebuffer, w, h, buf) {
			return nil
		}
		return sdrImage(buf, w, h, t.SDRWhiteValue())
	}
	buf := make([]byte, w*h*4)
	if !gl.ReadPixels(t.Framebuffer, w, h, buf) {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		copy(img.Pix[y*img.Stride:y*img.Stride+w*4], buf[(h-1-y)*w*4:(h-y)*w*4])
	}
	// The window is opaque; GL may leave alpha as the underlay wrote it.
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 0xff
	}
	return img
}

// sdrImage converts an HDR frame's linear pixels, bottom row first, to an
// sRGB image, as an SDR display shows it: what's brighter than SDR white,
// white in the surface, is cut off there, and so are colors outside sRGB.
func sdrImage(buf []float32, w, h int, white float32) *image.RGBA {
	// Values in steps finer than 8 bit sRGB's near black.
	const steps = 1 << 14
	var encoded [steps + 1]uint8
	for i := range encoded {
		v := float64(i) / steps
		if v <= 0.0031308 {
			v *= 12.92
		} else {
			v = 1.055*math.Pow(v, 1/2.4) - 0.055
		}
		encoded[i] = uint8(v*255 + .5)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		src, dst := buf[(h-1-y)*w*4:(h-y)*w*4], img.Pix[y*img.Stride:]
		for i, v := range src {
			switch v /= white; {
			case i%4 == 3:
				dst[i] = 0xff
			case v >= 1:
				dst[i] = 0xff
			case v > 0: // Not NaN either.
				dst[i] = encoded[int(v*steps+.5)]
			}
		}
	}
	return img
}
