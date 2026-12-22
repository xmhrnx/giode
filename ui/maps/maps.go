// Package maps draws Web Mercator tiles, point clusters and geographic
// overlays. No network service, API key or tile provider is assumed.
package maps

import (
	"fmt"
	"image"
	"math"

	"github.com/xmhrnx/giode/v2/ui"
)

type Point struct{ Latitude, Longitude float64 }
type Marker struct {
	Point
	Label string
}
type Tile struct{ Z, X, Y int }

// Tiles returns an already available image or nil. Load missing tiles
// asynchronously and request a redraw when they arrive.
type Tiles func(Tile) image.Image
type Map struct {
	Center        Point
	Zoom          int
	Markers       []Marker
	Lines         [][]Point
	ClusterRadius float32
	Tiles         Tiles
	Style         ui.Styles
	Position      *Point
	Overlay       func(p *ui.Painter, project func(Point) (float32, float32))
}

func project(p Point, world float64) (float64, float64) {
	lat := max(-85.05112878, min(85.05112878, p.Latitude)) * math.Pi / 180
	return (180 + p.Longitude) / 360 * world, (1 - math.Asinh(math.Tan(lat))/math.Pi) * world / 2
}

// Track updates the position marker and optionally recenters the viewport.
func (m *Map) Track(p Point, follow bool) {
	m.Position = &p
	if follow {
		m.Center = p
	}
}
func (m *Map) Pan(dx, dy float64) {
	span := math.Ldexp(256, max(0, min(22, m.Zoom)))
	x, y := project(m.Center, span)
	y = max(0, min(span, y+dy))
	m.Center = Point{math.Atan(math.Sinh(math.Pi*(1-2*y/span))) * 180 / math.Pi, math.Remainder((x+dx)*360/span-180, 360)}
}
func (m *Map) View() ui.Element {
	st := m.Style
	if st.Height == 0 {
		st.Height = 320
	}
	if st.Width == 0 {
		st.Width = -1
	}
	return ui.Canvas(st, m.draw)
}

type cluster struct {
	x, y   float32
	labels []string
}

func (m *Map) draw(p *ui.Painter) {
	w, h := p.Width(), p.Height()
	z := max(0, min(22, m.Zoom))
	n := 1 << z
	world := float64(n) * 256
	cx, cy := project(m.Center, world)
	left, top := cx-float64(w)/2, cy-float64(h)/2
	xy := func(pt Point) (float32, float32) {
		x, y := project(pt, world)
		return w/2 + float32(math.Remainder(x-cx, world)), float32(y - top)
	}
	p.Rect(0, 0, w, h, 0, "theme.surface")
	if m.Tiles != nil {
		for y := max(0, int(math.Floor(top/256))); y < n && float64(y*256) < top+float64(h); y++ {
			for x := int(math.Floor(left / 256)); float64(x*256) < left+float64(w); x++ {
				if im := m.Tiles(Tile{z, ((x % n) + n) % n, y}); im != nil {
					p.Image(im, float32(float64(x*256)-left), float32(float64(y*256)-top), 256, 256)
				}
			}
		}
	}
	for _, line := range m.Lines {
		for i := 1; i < len(line); i++ {
			x, y := xy(line[i-1])
			a, b := xy(line[i])
			if math.Abs(float64(x-a)) < world/2 {
				p.Line(x, y, a, b, 3, "theme.primary")
			}
		}
	}
	var groups []cluster
	index := map[image.Point]int{}
	for _, marker := range m.Markers {
		x, y := xy(marker.Point)
		if x < 0 || x > w || y < 0 || y > h {
			continue
		}
		if r := m.ClusterRadius; r > 0 {
			k := image.Pt(int(x/r), int(y/r))
			if i, ok := index[k]; ok {
				g := &groups[i]
				g.labels = append(g.labels, marker.Label)
				g.x += (x - g.x) / float32(len(g.labels))
				g.y += (y - g.y) / float32(len(g.labels))
				continue
			}
			index[k] = len(groups)
		}
		groups = append(groups, cluster{x, y, []string{marker.Label}})
	}
	for _, g := range groups {
		if len(g.labels) > 1 {
			p.Circle(g.x, g.y, 14, "theme.primary")
			p.Text(g.x, g.y, fmt.Sprint(len(g.labels)), ui.TextAnchorCenter, ui.Styles{Color: "#ffffff", FontSize: 12})
		} else {
			p.Circle(g.x, g.y, 6, "theme.primary")
			if g.labels[0] != "" {
				p.Text(g.x, g.y-10, g.labels[0], ui.TextAnchorBottom)
			}
		}
	}
	if m.Position != nil {
		x, y := xy(*m.Position)
		p.Circle(x, y, 10, "#ffffff")
		p.Circle(x, y, 7, "#1664da")
	}
	if m.Overlay != nil {
		m.Overlay(p, xy)
	}
}
