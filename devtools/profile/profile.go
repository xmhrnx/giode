// Package profile records calls inserted by giode dev. It deliberately has no
// UI dependencies, so it can be imported by any instrumented package.
package profile

import (
	"sync"
	"sync/atomic"
	"time"
)

// Site identifies a function, method or closure in the source module.
type Site struct {
	Name, Source string
}

// Function aggregates all completed calls, including time in callees.
type Function struct {
	Site
	Count       uint64
	Total, Peak time.Duration
}

// Call is a single invocation, timed relative to the start of recording.
type Call struct {
	Site
	Start, Duration time.Duration
}

const historySize = 2048

// Recording retains per-function totals and a bounded list of individual calls.
type Recording struct {
	samples   []Memory
	start     time.Time
	mu        sync.Mutex
	functions map[Site]Function
	count     uint64
	history   [historySize]Call
}

var active atomic.Pointer[Recording]

// Start activates a new process-wide capture.
func Start() *Recording {
	r := &Recording{start: time.Now(), functions: make(map[Site]Function)}
	active.Store(r)
	return r
}

// Stop freezes this capture without affecting later sessions.
func (r *Recording) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	active.CompareAndSwap(r, nil)
}

// Enter returns a token for a deferred Leave. One atomic load is enough
// when idle. A call spanning two recordings cannot leak into the next one.
func Enter(name, source string) Span {
	r := active.Load()
	if r == nil {
		return Span{}
	}
	return Span{r, Site{name, source}, time.Now()}
}

// Span tracks an invocation until it returns.
type Span struct {
	recording *Recording
	site      Site
	start     time.Time
}

// Leave records the time spent in this invocation, including deferred work.
func (s Span) Leave() {
	r := s.recording
	if r == nil {
		return
	}
	elapsed := time.Since(s.start)
	r.mu.Lock()
	defer r.mu.Unlock()
	if active.Load() != r {
		return
	}
	f := r.functions[s.site]
	f.Site = s.site
	f.Count++
	f.Total += elapsed
	f.Peak = max(f.Peak, elapsed)
	r.functions[s.site] = f
	r.history[r.count%historySize] = Call{s.site, s.start.Sub(r.start), elapsed}
	r.count++
}

// Snapshot copies totals or the bounded history in reverse completion order.
func (r *Recording) Snapshot(history bool) (count uint64, funcs []Function, calls []Call) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if history {
		calls = make([]Call, min(r.count, historySize))
		for i := range calls {
			calls[i] = r.history[(r.count-1-uint64(i))%historySize]
		}
	} else {
		funcs = make([]Function, 0, len(r.functions))
		for _, f := range r.functions {
			funcs = append(funcs, f)
		}
	}
	return r.count, funcs, calls
}
