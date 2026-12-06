package base

import (
	"image"
	"slices"
)

// captionArea is an area registered with CaptionArea this frame.
type captionArea struct {
	at      *image.Point
	size    image.Point
	caption bool
}

var (
	captionAreas []captionArea
	// captionButtons is where the system draws the window buttons over
	// the view; see SetCaptionButtons.
	captionButtons image.Rectangle
)

// CaptionArea marks a size-d area at the current paint position as the
// window's title bar - which drags the window, double-clicks to
// maximize and opens the system menu - when caption is set, or, inside
// one, as part of it that takes the pointer itself: a button, a tab, a
// menu. Later areas are above earlier ones. TitleBar marks its own; the
// platform reads them where the system hit-tests the window itself
// (Windows, with content under its title bar).
func CaptionArea(size image.Point, caption bool) {
	if measuring > 0 || size.X <= 0 || size.Y <= 0 {
		return
	}
	p := new(image.Point)
	TrackPosition(p)
	captionAreas = append(captionAreas, captionArea{p, size, caption})
}

// CaptionHit reports whether p, in window pixels, is on a title bar
// marked with CaptionArea in areas, the frame's from CaptionAreas.
func CaptionHit(areas []CaptionRect, p image.Point) bool {
	for _, area := range slices.Backward(areas) {
		if p.In(area.Rect) {
			return area.Caption
		}
	}
	return false
}

// CaptionRect is an area marked with CaptionArea, in window pixels.
type CaptionRect struct {
	Rect    image.Rectangle
	Caption bool
}

// CaptionAreas returns the areas marked with CaptionArea in the frame
// just laid out, bottom to top. Call it after the frame's layout.
func CaptionAreas() []CaptionRect {
	out := make([]CaptionRect, len(captionAreas))
	for i, a := range captionAreas {
		out[i] = CaptionRect{Rect: image.Rectangle{Min: *a.at, Max: a.at.Add(a.size)}, Caption: a.caption}
	}
	return out
}

// SetCaptionButtons records where the system draws the window's
// buttons over the view, in window pixels, for the frame about to be
// laid out: a window whose content runs under its title bar keeps them
// (Windows). The app sets it before each window's frame; empty when the
// window has none over its view.
func SetCaptionButtons(r image.Rectangle) { captionButtons = r }

// CaptionButtons returns where the system draws the window's buttons
// over the view, or an empty rectangle; see SetCaptionButtons. A title
// bar with native buttons leaves that room clear.
func CaptionButtons() image.Rectangle { return captionButtons }
