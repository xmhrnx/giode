package icon

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"golang.org/x/exp/shiny/iconvg"
)

func (i *imageEl) WebNode() dom.Node   { return dom.Image(i.img, "", i.st) }
func (m *missingEl) WebNode() dom.Node { return dom.Styled("span", m.st).With("aria-hidden", true) }
func webSVG(st styles.Styles, x, y, w, h float32) dom.Node {
	return dom.Styled("svg", st).With("width", 24).With("height", 24).With("viewBox", fmt.Sprint(x, " ", y, " ", w, " ", h)).With("aria-hidden", true)
}

func webPath(p compiled, fill, stroke string, width float32, evenOdd bool) dom.Node {
	var path strings.Builder
	for _, s := range p {
		path.WriteByte(s.op)
		n := 0
		switch s.op {
		case 'M', 'L':
			n = 1
		case 'Q':
			n = 2
		case 'C':
			n = 3
		}
		for _, point := range s.pts[:n] {
			fmt.Fprintf(&path, "%g %g ", point.X, point.Y)
		}
	}
	n := dom.El("path", dom.Attrs{"d": path.String(), "fill": fill, "stroke": stroke, "stroke-width": width})
	if evenOdd {
		n = n.With("fill-rule", "evenodd")
	}
	return n
}

func (i *svgEl) WebNode() dom.Node {
	fill, stroke := "currentColor", "none"
	if i.stroke > 0 {
		fill, stroke = stroke, fill
	}
	return webSVG(i.st, 0, 0, i.viewW, i.viewH).Add(webPath(i.path, fill, stroke, i.stroke, i.evenOdd))
}

func (i *docEl) WebNode() dom.Node {
	d := i.doc
	n := webSVG(i.st, d.viewX, d.viewY, d.viewW, d.viewH)
	paint := func(v string) string {
		if v == "none" || v == "" {
			return "none"
		}
		if !i.colored {
			return "currentColor"
		}
		return v
	}
	for _, s := range d.shapes {
		n = n.Add(webPath(s.path, paint(s.fill), paint(s.stroke), s.strokeWidth, s.evenOdd))
	}
	return n
}

func (i *iconvgEl) WebNode() dom.Node {
	meta, err := iconvg.DecodeMetadata(i.data)
	if err != nil {
		return dom.El("span", nil)
	}
	w, h := int(i.st.Width), int(i.st.Height)
	if w <= 0 {
		w = 24
	}
	if h <= 0 {
		h = w
	}
	img := image.NewRGBA(image.Rect(0, 0, min(2048, w*2), min(2048, h*2)))
	var r iconvg.Rasterizer
	r.SetDstImage(img, img.Bounds(), draw.Src)
	col := elements.ResolveColor(i.st.Color)
	meta.Palette[0] = color.RGBAModel.Convert(col).(color.RGBA)
	if err := iconvg.Decode(&r, i.data, &iconvg.DecodeOptions{Palette: &meta.Palette}); err != nil {
		return dom.El("span", nil)
	}
	return dom.Image(img, "", i.st).With("width", w).With("height", h)
}
