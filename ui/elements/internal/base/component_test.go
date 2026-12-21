package base

import (
	"context"
	"testing"
)

func TestLifetime(t *testing.T) {
	var ctx context.Context
	var events string
	for _, show := range []bool{true, true, false, false} {
		BeginFrame()
		if show {
			c := Component("panel", func() Element { return nil }).OnMount(func(parent context.Context) { ctx = parent; events += "m" }).OnUpdate(func() { events += "u" }).OnUnmount(func() { events += "x" })
			c.WebNode()
		}
		EndFrame()
	}
	if events != "mux" || ctx.Err() == nil {
		t.Fatal(events)
	}
}

func TestMeasureDoesNotMountComponent(t *testing.T) {
	BeginFrame()
	defer EndFrame()
	c := Component("measure", func() Element { return stubEl{w: 40, h: 20} }).
		OnMount(func(context.Context) { t.Error("measurement mounted a component") })
	if got := Measure(memoGtx(), c).Size; got.X != 40 || got.Y != 20 {
		t.Fatal(got)
	}
}
