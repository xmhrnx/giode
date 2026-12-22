package base

import (
	"testing"

	"github.com/xmhrnx/giode/v2/ui/state"
)

func TestWebMemoReads(t *testing.T) {
	x, y := state.New(1), state.New(0)
	builds := 0
	render := func() {
		BeginFrame()
		m := Memo("x", func() Element { builds++; x.Get(); return nil })
		m.(*memoEl).WebNode()
		EndFrame()
	}
	render()
	y.Set(1)
	render()
	if builds != 1 {
		t.Fatal(builds)
	}
	x.Set(2)
	render()
	if builds != 2 {
		t.Fatal(builds)
	}
	BeginFrame()
	EndFrame()
	render()
	if builds != 3 {
		t.Fatal(builds)
	}
}
