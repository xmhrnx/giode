package webdom

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func tracks(value properties.GridTracks) string {
	spec := value.Parse()
	var columns []string
	for _, track := range spec.Tracks {
		size := "auto"
		switch track.Kind {
		case properties.TrackFixed:
			size = fmt.Sprintf("%gpx", track.Size)
		case properties.TrackFr:
			size = fmt.Sprintf("%gfr", track.Size)
		}
		if track.Min > 0 {
			size = fmt.Sprintf("minmax(%gpx,%s)", track.Min, size)
		}
		columns = append(columns, size)
	}
	result := strings.Join(columns, " ")
	if spec.AutoFill {
		return "repeat(auto-fill," + result + ")"
	}
	return result
}

func placement(span properties.GridSpan) string {
	if span.Start > 0 {
		return fmt.Sprintf("%d / span %d", span.Start, max(1, span.Span))
	}
	if span.Span > 0 {
		return fmt.Sprintf("span %d", span.Span)
	}
	return ""
}

func htmlStyle(value any) string {
	if st, ok := value.(styles.Styles); ok {
		return CSS(st, st.Display == "grid" || st.FlexDirection != "")
	}
	return fmt.Sprint(value)
}

func color(c string) string {
	if !strings.HasPrefix(c, "theme.") {
		return c
	}
	v := properties.CalcColor(c)
	return fmt.Sprintf("#%02x%02x%02x%02x", v.R, v.G, v.B, v.A)
}

// CSS translates the shared layout properties. Numeric lengths are CSS pixels.
func CSS(s styles.Styles, container bool) string {
	var b strings.Builder
	set := func(k, v string) {
		if v != "" {
			fmt.Fprintf(&b, "%s:%s;", k, v)
		}
	}
	px := func(k string, n int) {
		if n != 0 {
			set(k, fmt.Sprint(n)+"px")
		}
	}
	dimension := func(k string, n int, pct float64) {
		switch {
		case pct != 0:
			set(k, fmt.Sprint(pct)+"%")
		case n == -1:
			set(k, "100%")
		default:
			px(k, n)
		}
	}
	inset := func(k string, i properties.Inset) {
		if i != (properties.Inset{}) {
			i = i.Physical(false)
			set(k, fmt.Sprintf("%dpx %dpx %dpx %dpx", i.Top, i.Right, i.Bottom, i.Left))
		}
	}
	if container {
		if s.Display == "grid" {
			set("display", "grid")
			set("grid-template-columns", tracks(s.GridColumns))
			set("grid-template-rows", tracks(s.GridRows))
		} else {
			set("display", "flex")
			set("flex-direction", string(s.FlexDirection))
			if s.Wrap == "" && s.FlexDirection != "column" {
				set("flex-wrap", "wrap")
			} else {
				set("flex-wrap", string(s.Wrap))
			}
		}
		set("align-items", string(s.Align))
		set("justify-content", string(s.Justify))
		px("gap", int(s.Gap))
		px("row-gap", int(s.RowGap))
	}
	if s.Display == "none" {
		set("display", "none")
	}
	set("position", string(s.Position))
	px("top", int(s.Top))
	px("right", int(s.Right))
	px("bottom", int(s.Bottom))
	px("left", int(s.Left))
	if s.ZIndex != 0 {
		set("z-index", fmt.Sprint(s.ZIndex))
	}
	px("min-width", int(s.MinWidth))
	px("min-height", int(s.MinHeight))
	px("max-width", int(s.MaxWidth))
	px("max-height", int(s.MaxHeight))
	if s.AspectRatio > 0 {
		set("aspect-ratio", fmt.Sprint(s.AspectRatio))
	}
	set("overflow", string(s.Overflow))
	set("visibility", string(s.Visibility))
	set("cursor", string(s.Cursor))
	set("object-fit", string(s.Fit))
	set("text-decoration", string(s.TextDecoration))
	set("text-overflow", string(s.TextOverflow))
	if s.LetterSpacing != 0 {
		set("letter-spacing", fmt.Sprintf("%gpx", s.LetterSpacing))
	}
	if s.LineHeight > 0 {
		set("line-height", fmt.Sprintf("%gpx", s.LineHeight))
	}
	if shadow := s.BoxShadow; shadow.Color != "" {
		set("box-shadow", fmt.Sprintf("%dpx %dpx %dpx %dpx %s", shadow.X, shadow.Y, shadow.Blur, shadow.Spread, color(shadow.Color)))
	}
	var layers []string
	if s.BackgroundImage != nil {
		if src := encodeImage(s.BackgroundImage); src != "" {
			layers = append(layers, "url("+string(src)+")")
			set("background-size", string(s.BackgroundFit))
			set("background-position", "center")
			set("background-repeat", "no-repeat")
		}
	}
	if g := Gradient(s.BackgroundGradient); g != "" {
		layers = append(layers, g)
	}
	set("background-image", strings.Join(layers, ","))
	set("grid-column", placement(s.GridColumn))
	set("grid-row", placement(s.GridRow))
	dimension("width", int(s.Width), float64(s.WidthPct))
	dimension("height", int(s.Height), float64(s.HeightPct))
	if s.FlexGrow > 0 {
		set("flex-grow", fmt.Sprint(s.FlexGrow))
		set("flex-basis", "0")
		if s.MinHeight == 0 {
			set("min-height", "0")
		}
		if s.MinWidth == 0 {
			set("min-width", "0")
		}
	}
	inset("padding", s.Padding)
	inset("margin", s.Margin)
	set("background-color", color(string(s.Background)))
	set("color", color(s.Color))
	if s.BorderWidth > 0 {
		set("border-style", "solid")
		px("border-width", int(s.BorderWidth))
	}
	set("border-color", color(string(s.BorderColor)))
	px("border-radius", int(s.BorderRadius))
	if s.FontSize > 0 {
		set("font-size", fmt.Sprintf("%gpx", s.FontSize))
	}
	if s.FontWeight != "" {
		set("font-weight", fmt.Sprint(400+int(s.FontWeight.Weight())))
	}
	set("font-family", string(s.FontFamily))
	set("font-style", string(s.FontStyle))
	set("text-align", string(s.TextAlign))
	if t := s.Transform; !t.IsIdentity() {
		sx, sy := t.ScaleX, t.ScaleY
		if sx == 0 {
			sx = t.Scale
		}
		if sy == 0 {
			sy = t.Scale
		}
		if sx == 0 {
			sx = 1
		}
		if sy == 0 {
			sy = 1
		}
		set("transform", fmt.Sprintf("translate(%dpx,%dpx) rotate(%gdeg) scale(%g,%g)", t.TranslateX, t.TranslateY, t.Rotate, sx, sy))
		if t.OriginX != 0 || t.OriginY != 0 {
			set("transform-origin", fmt.Sprintf("%g%% %g%%", t.OriginX*100, t.OriginY*100))
		}
	}
	if s.Opacity != 0 {
		set("opacity", fmt.Sprint(s.Opacity))
	}
	return b.String()
}
func Color(value string) string { return color(value) }

func Gradient(g properties.BackgroundGradient) string {
	if g == nil || len(g.Stops) < 2 {
		return ""
	}
	angle := g.Angle
	if angle == 0 {
		angle = 180
	}
	stops := []string{fmt.Sprintf("%gdeg", angle)}
	for _, stop := range g.Stops {
		stops = append(stops, fmt.Sprintf("%s %g%%", color(string(stop.Color)), 100*stop.Offset))
	}
	return "linear-gradient(" + strings.Join(stops, ",") + ")"
}
