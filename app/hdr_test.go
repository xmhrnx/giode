package app

import (
	"math"
	"testing"

	"github.com/xmhrnx/giode/v2/internal/platform/giopatch"
)

func TestSDRImage(t *testing.T) {
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	for _, white := range []float32{1, 2.5} {
		// Two pixels wide, two high, bottom row first.
		buf := []float32{
			0, white, 4 * white, 0,
			-0.5, nan, inf, 1,
			0.2158605 * white, 0.0015 * white, 0.5 * white, 0.3,
			white * 0.999999, 1e-9, -inf, 1,
		}
		img := sdrImage(buf, 2, 2, white)
		want := []uint8{
			128, 5, 188, 255,
			255, 0, 0, 255,
			0, 255, 255, 255,
			0, 0, 255, 255,
		}
		for i, v := range want {
			if img.Pix[i] != v {
				t.Errorf("white %v: byte %d is %d, want %d", white, i, img.Pix[i], v)
			}
		}
	}
	// Every sRGB value of the UI comes back as it was.
	for v := range 256 {
		f := float64(v) / 255
		if f <= 0.04045 {
			f /= 12.92
		} else {
			f = math.Pow((f+0.055)/1.055, 2.4)
		}
		l := float32(f * 2.5375)
		if got := sdrImage([]float32{l, l, l, 1}, 1, 1, 2.5375).Pix[0]; int(got) != v {
			t.Errorf("%d comes back as %d", v, got)
		}
	}
}

func TestGPUTarget_HDR(t *testing.T) {
	sdr := gpuTarget(int(GPUOpenGL), 3, 0, 40, 30, giopatch.Surface{SDRWhite: 200, PeakBrightness: 1000})
	if sdr.HDR || sdr.ColorSpace != GPUColorSRGB || sdr.SDRWhiteValue() != 1 || sdr.SDRWhite != 200 || sdr.PeakBrightness != 1000 {
		t.Errorf("SDR target %+v", sdr)
	}
	scrgb := gpuTarget(int(GPUOpenGL), 0, 0, 40, 30, giopatch.Surface{HDR: true, ColorSpace: 2, SDRWhite: 240, PeakBrightness: 1000})
	if !scrgb.HDR || scrgb.ColorSpace != GPUColorSCRGB || scrgb.SDRWhiteValue() != 3 {
		t.Errorf("scRGB target %+v, white %v", scrgb, scrgb.SDRWhiteValue())
	}
	linear := gpuTarget(int(GPUOpenGL), 0, 0, 40, 30, giopatch.Surface{HDR: true, ColorSpace: 1, SDRWhite: 203})
	if linear.ColorSpace != GPUColorLinear || linear.SDRWhiteValue() != 1 {
		t.Errorf("linear target %+v, white %v", linear, linear.SDRWhiteValue())
	}
}

// Without the patches, and without a window, SetHDR does nothing.
func TestSetHDR_Unavailable(t *testing.T) {
	new(App).SetHDR(true)
	a := New(Config{Title: "hdr"})
	a.SetHDR(true)
	a.SetHDR(false)
}
