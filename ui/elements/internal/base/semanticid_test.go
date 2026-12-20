package base

import (
	"image"
	"runtime"
	"testing"
	"weak"

	"gioui.org/layout"
)

func TestSemanticTargetLifetime(t *testing.T) {
	type control struct{ data [4096]byte }
	type action struct {
		owner *control
		index int
	}
	record := func(target any) string {
		BeginSemantics()
		RecordSemantic(layout.Context{}, SemanticNode{Kind: SemanticButton, Target: target}, image.Pt(20, 20))
		return EndSemantics()[0].ID
	}
	live := new(control)
	id := record(live)
	var discarded []weak.Pointer[control]
	for i := range 1000 {
		c := new(control)
		discarded = append(discarded, weak.Make(c))
		if i%2 == 0 {
			record(c)
		} else {
			record(action{c, i})
		}
	}
	visible := action{live, 1}
	actionID := record(visible)
	for range 128 {
		if got := record(visible); got != actionID {
			t.Fatalf("visible action ID changed from %q to %q", actionID, got)
		}
	}
	runtime.GC()
	runtime.GC()
	count := 0
	for _, ref := range discarded {
		if ref.Value() != nil {
			count++
		}
	}
	if count != 0 {
		t.Errorf("semantic IDs retained %d discarded controls (%d bytes)", count, count*4096)
	}
	if got := record(live); got != id {
		t.Errorf("live control ID changed from %q to %q", id, got)
	}
}
