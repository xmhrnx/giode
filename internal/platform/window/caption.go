package window

import "image"

const (
	htMinButton = 8
	htMaxButton = 9
	htClose     = 20
)

func isCaptionButton(hit uintptr) bool {
	return hit == htMinButton || hit == htMaxButton || hit == htClose
}

// DWM reports window-relative bounds. A maximized window extends past
// the monitor, so its client origin includes the off-screen top border.
func clientCaptionBounds(buttons image.Rectangle, clientOrigin image.Point) image.Rectangle {
	bounds := buttons.Sub(clientOrigin)
	if bounds.Empty() || bounds.Max.Y <= 0 {
		return image.Rectangle{}
	}
	bounds.Min.Y = 0 // keep the top resize inset transparent too
	return bounds
}

// TITLEBARINFOEX has one entry for the title bar and five children.
// RECT fields are left, top, right, bottom in screen pixels.
type titleBarInfoEx struct {
	size  uint32
	title [4]int32
	state [6]uint32
	rects [6][4]int32
}

func (info *titleBarInfoEx) hit(screenX int) uintptr {
	for i, hit := range [...]uintptr{2: htMinButton, 3: htMaxButton, 5: htClose} {
		const unavailable = 0x1 | 0x8000 | 0x10000 // disabled, invisible or offscreen
		if hit == 0 || info.state[i]&unavailable != 0 {
			continue
		}
		rect := info.rects[i]
		if screenX >= int(rect[0]) && screenX < int(rect[2]) {
			return hit
		}
	}
	return 0
}
