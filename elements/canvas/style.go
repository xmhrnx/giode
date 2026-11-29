package canvas

// LineCap is how an open stroke's ends are drawn.
type LineCap uint8

const (
	// CapButt ends the stroke flat at the end point.
	CapButt LineCap = iota
	// CapRound ends it in a half circle.
	CapRound
	// CapSquare ends it in half a square past the end point.
	CapSquare
)

// LineJoin is how a stroke turns its corners.
type LineJoin uint8

const (
	// JoinMiter extends the edges to a point, beveled past MiterLimit.
	JoinMiter LineJoin = iota
	// JoinRound rounds corners.
	JoinRound
	// JoinBevel cuts corners off.
	JoinBevel
)

// StrokeStyle is how Path.StrokeWith draws a stroke, as SVG and PDF
// strokes are drawn.
type StrokeStyle struct {
	Cap  LineCap
	Join LineJoin
	// MiterLimit is the most a miter join may reach past the stroke, in
	// stroke widths, before it's beveled; 0 is 4, SVG's default.
	MiterLimit float32
	// Dashes are the lengths, in dp, of the dashes and the gaps between
	// them, repeating: {6, 3} is 6dp on, 3dp off. Empty is solid.
	Dashes []float32
	// DashOffset is how far into the dash pattern the stroke starts.
	DashOffset float32
}

// BlendMode is how a Layer combines with what's under it, as in CSS
// mix-blend-mode and PDF.
type BlendMode uint8

const (
	BlendNormal BlendMode = iota
	BlendMultiply
	BlendScreen
	BlendOverlay
	BlendDarken
	BlendLighten
	BlendColorDodge
	BlendColorBurn
	BlendHardLight
	BlendSoftLight
	BlendDifference
	BlendExclusion
	BlendHue
	BlendSaturation
	BlendColor
	BlendLuminosity
)

// LayerStyle is how Painter.Layer draws its contents onto the canvas.
type LayerStyle struct {
	// Opacity fades the whole layer, 0 to 1, after its contents are
	// drawn: overlapping shapes don't show through each other. 0 leaves
	// it opaque.
	Opacity float32
	// Blur blurs the layer, in dp: the standard deviation of a Gaussian
	// blur, as CSS blur() and SVG feGaussianBlur take it.
	Blur float32
	// Blend combines the layer with what's under it.
	Blend BlendMode
}

func (s LayerStyle) opacity() float32 {
	if s.Opacity <= 0 || s.Opacity > 1 {
		return 1
	}
	return s.Opacity
}
