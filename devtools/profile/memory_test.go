package profile

import (
	"testing"
	"time"
)

func TestMemoryAndBudgets(t *testing.T) {
	r := Start()
	s := r.MemoryHistory()
	r.Stop()
	if len(s) != 1 || s[0].Heap == 0 || len(r.MemoryHistory()) != 1 {
		t.Fatal(s)
	}
	limit := Budget{Frame: 16 * time.Millisecond, BinaryBytes: 100}
	if limit.Check(Budget{Frame: 17 * time.Millisecond}) == nil || limit.Check(Budget{BinaryBytes: 101}) == nil || limit.Check(Budget{HeapBytes: 100}) != nil {
		t.Fatal("invalid thresholds")
	}
}
