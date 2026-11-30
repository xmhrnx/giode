package base

import "image"

// firstClick is an area registered with FirstClickArea this frame.
type firstClick struct {
	at   *image.Point
	size image.Point
}

var firstClicks []firstClick

// FirstClickArea marks a size-d area at the current paint position as
// taking a click while its window isn't in front: a custom title bar,
// whose buttons and tabs work at the first click as a native title
// bar's do. Elsewhere such a click only brings the window to the front
// on macOS, as it does in other Mac apps. Other systems deliver every
// click; there it changes nothing.
func FirstClickArea(size image.Point) {
	if measuring > 0 || size.X <= 0 || size.Y <= 0 {
		return
	}
	p := new(image.Point)
	TrackPosition(p)
	firstClicks = append(firstClicks, firstClick{p, size})
}

// FirstClickAreas returns the areas registered with FirstClickArea in
// the frame just laid out, in window pixels. Call it after the frame's
// layout, when their positions are final.
func FirstClickAreas() []image.Rectangle {
	out := make([]image.Rectangle, len(firstClicks))
	for i, f := range firstClicks {
		out[i] = image.Rectangle{Min: *f.at, Max: f.at.Add(f.size)}
	}
	return out
}
