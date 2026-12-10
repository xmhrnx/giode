package elements

import (
	"github.com/xmhrnx/giode/v2/ui/elements/canvas"
	"github.com/xmhrnx/giode/v2/ui/elements/divider"
	"github.com/xmhrnx/giode/v2/ui/elements/glyph"
	"github.com/xmhrnx/giode/v2/ui/elements/raw"
	"github.com/xmhrnx/giode/v2/ui/elements/responsive"
	"github.com/xmhrnx/giode/v2/ui/elements/table"
)

// Raw, Divider, Glyph, Canvas, Responsive and Table, re-exported from
// their own subpackages.
type (
	TableElement = table.Element
	// RawFunc adapts a function to the Element interface.
	RawFunc = raw.RawFunc
	// DividerElement is a thin horizontal line.
	DividerElement = divider.DividerElement
	// Canvas's Painter draws on a Canvas, in dp.
	Painter = canvas.Painter
	// Path is a shape built from lines and curves, in dp.
	Path = canvas.Path
	// TextAnchor is the point of a text Painter.Text puts at (x, y).
	TextAnchor = canvas.TextAnchor
	// Breakpoint is a simplified media query.
	Breakpoint = responsive.Breakpoint
)

var (
	Raw         = raw.Raw
	Divider     = divider.Divider
	Glyph       = glyph.Glyph
	SizedPx     = glyph.SizedPx
	OffsetPx    = glyph.OffsetPx
	Canvas      = canvas.Canvas
	Responsive  = responsive.Responsive
	Table       = table.Table
	TableRow    = table.TableRow
	TableHeader = table.TableHeader
	TableCell   = table.TableCell
)

// The points of a text Painter.Text can put at (x, y).
const (
	TextAnchorTopLeft     = canvas.TextAnchorTopLeft
	TextAnchorTop         = canvas.TextAnchorTop
	TextAnchorTopRight    = canvas.TextAnchorTopRight
	TextAnchorLeft        = canvas.TextAnchorLeft
	TextAnchorCenter      = canvas.TextAnchorCenter
	TextAnchorRight       = canvas.TextAnchorRight
	TextAnchorBottomLeft  = canvas.TextAnchorBottomLeft
	TextAnchorBottom      = canvas.TextAnchorBottom
	TextAnchorBottomRight = canvas.TextAnchorBottomRight
)

// Canvas stroke styles and layers: Path.StrokeWith takes a StrokeStyle
// (caps, joins, miter limit, dashes), Painter.Layer a LayerStyle
// (opacity, blur, blend mode).
type (
	StrokeStyle = canvas.StrokeStyle
	LineCap     = canvas.LineCap
	LineJoin    = canvas.LineJoin
	BlendMode   = canvas.BlendMode
	LayerStyle  = canvas.LayerStyle
)

const (
	CapButt         = canvas.CapButt
	CapRound        = canvas.CapRound
	CapSquare       = canvas.CapSquare
	JoinMiter       = canvas.JoinMiter
	JoinRound       = canvas.JoinRound
	JoinBevel       = canvas.JoinBevel
	BlendNormal     = canvas.BlendNormal
	BlendMultiply   = canvas.BlendMultiply
	BlendScreen     = canvas.BlendScreen
	BlendOverlay    = canvas.BlendOverlay
	BlendDarken     = canvas.BlendDarken
	BlendLighten    = canvas.BlendLighten
	BlendColorDodge = canvas.BlendColorDodge
	BlendColorBurn  = canvas.BlendColorBurn
	BlendHardLight  = canvas.BlendHardLight
	BlendSoftLight  = canvas.BlendSoftLight
	BlendDifference = canvas.BlendDifference
	BlendExclusion  = canvas.BlendExclusion
	BlendHue        = canvas.BlendHue
	BlendSaturation = canvas.BlendSaturation
	BlendColor      = canvas.BlendColor
	BlendLuminosity = canvas.BlendLuminosity
)

// Canvas transforms, gradients, images, recordings and raw paths:
// Painter.Transform takes an Affine, Path.FillGradient a Gradient,
// Painter.Record returns a Recording to Draw, and RawPath strokes with
// caps, joins and dashes for raw Gio drawing.
type (
	Affine       = canvas.Affine
	Gradient     = canvas.Gradient
	GradientKind = canvas.GradientKind
	Recording    = canvas.Recording
	RawPath      = canvas.RawPath
)

const (
	GradientLinear = canvas.GradientLinear
	GradientRadial = canvas.GradientRadial
)

var (
	NewLinearGradient = canvas.NewLinearGradient
	NewRadialGradient = canvas.NewRadialGradient
	BlurImage         = canvas.BlurImage
	BlendImage        = canvas.BlendImage
)
