package window

import (
	"image"
	"testing"
)

func TestCaptionClientCoordinates(t *testing.T) {
	for _, tc := range []struct {
		name    string
		buttons image.Rectangle
		origin  image.Point
		want    image.Rectangle
	}{
		{"restored", image.Rect(670, 1, 808, 32), image.Pt(8, 0), image.Rect(662, 0, 800, 32)},
		{"maximized", image.Rect(1790, 8, 1928, 38), image.Pt(8, 8), image.Rect(1782, 0, 1920, 30)},
		{"125 percent", image.Rect(837, 10, 1010, 49), image.Pt(10, 10), image.Rect(827, 0, 1000, 39)},
		{"offscreen", image.Rect(100, 0, 200, 8), image.Pt(8, 8), image.Rectangle{}},
	} {
		if got := clientCaptionBounds(tc.buttons, tc.origin); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestCaptionButtonHits(t *testing.T) {
	// Maximized on the monitor left of the primary, with unequal widths.
	var info titleBarInfoEx
	info.rects[2] = [4]int32{-173, 0, -116, 39}
	info.rects[3] = [4]int32{-116, 0, -58, 39}
	info.rects[5] = [4]int32{-58, 0, 0, 39}
	for x, want := range map[int]uintptr{
		-174: 0, -173: htMinButton, -117: htMinButton,
		-116: htMaxButton, -59: htMaxButton,
		-58: htClose, -1: htClose, 0: 0,
	} {
		if got := info.hit(x); got != want {
			t.Errorf("hit at %d = %d, want %d", x, got, want)
		}
	}
	for _, state := range []uint32{1, 0x8000, 0x10000} {
		info.state[3] = state
		if info.hit(-80) != 0 {
			t.Errorf("unavailable maximize button took a click with state %#x", state)
		}
	}
}
