package maps

import (
	"math"
	"testing"
)

func TestPanAndTracking(t *testing.T) {
	m := Map{Center: Point{0, 179}, Zoom: 2}
	m.Pan(256, 0)
	if math.Abs(m.Center.Longitude+91) > 1e-5 {
		t.Fatal(m.Center)
	}
	p := Point{12, 90}
	m.Track(p, true)
	if m.Center != p || *m.Position != p {
		t.Fatal(m)
	}
}
