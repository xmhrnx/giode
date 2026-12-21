package profile

import (
	"fmt"
	"io"
	"runtime/metrics"
	"runtime/pprof"
	"time"
)

// Memory samples process-wide Go heap metrics. Live is the estimate from
// the last completed GC. Objects includes allocations since that collection.
type Memory struct {
	At                                                       time.Duration
	Heap, Live, Objects, Allocated, Allocations, Collections uint64
}

func memory(at time.Duration) Memory {
	s := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}, {Name: "/gc/heap/live:bytes"}, {Name: "/gc/heap/objects:objects"}, {Name: "/gc/heap/allocs:bytes"}, {Name: "/gc/heap/allocs:objects"}, {Name: "/gc/cycles/total:gc-cycles"}}
	metrics.Read(s)
	return Memory{at, s[0].Value.Uint64(), s[1].Value.Uint64(), s[2].Value.Uint64(), s[3].Value.Uint64(), s[4].Value.Uint64(), s[5].Value.Uint64()}
}

// MemoryHistory returns samples newest first, at most four per second.
func (r *Recording) MemoryHistory() []Memory {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Since(r.start)
	if active.Load() == r && (len(r.samples) == 0 || now-r.samples[len(r.samples)-1].At >= 250*time.Millisecond) {
		if len(r.samples) == 240 {
			copy(r.samples, r.samples[1:])
			r.samples = r.samples[:239]
		}
		r.samples = append(r.samples, memory(now))
	}
	out := make([]Memory, len(r.samples))
	for i, s := range r.samples {
		out[len(out)-1-i] = s
	}
	return out
}

// WriteHeap writes a Go heap profile for go tool pprof, including sampled
// in-use objects and allocation sites.
func WriteHeap(w io.Writer) error { return pprof.WriteHeapProfile(w) }

// Budget sets optional upper bounds. Zero disables a bound.
type Budget struct {
	Startup, Frame                      time.Duration
	BinaryBytes, HeapBytes, Allocations uint64
}

func (limit Budget) Check(actual Budget) error {
	var failures []string
	check := func(name string, n, max uint64) {
		if max > 0 && n > max {
			failures = append(failures, fmt.Sprintf("%s %d > %d", name, n, max))
		}
	}
	check("startup ns", uint64(actual.Startup), uint64(limit.Startup))
	check("frame ns", uint64(actual.Frame), uint64(limit.Frame))
	check("binary bytes", actual.BinaryBytes, limit.BinaryBytes)
	check("heap bytes", actual.HeapBytes, limit.HeapBytes)
	check("allocations", actual.Allocations, limit.Allocations)
	if len(failures) > 0 {
		return fmt.Errorf("performance budget exceeded: %v", failures)
	}
	return nil
}
