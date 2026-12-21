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
