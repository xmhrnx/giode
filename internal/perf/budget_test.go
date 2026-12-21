package perf

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/xmhrnx/giode/v2/devtools/profile"
)

// Enable on a controlled runner. Timings measured under -race or concurrent
// builds are not comparable with an uninstrumented development workload.
func TestChatBudget(t *testing.T) {
	if os.Getenv("GIODE_PERF_BUDGET") == "" {
		t.Skip("set GIODE_PERF_BUDGET to check a local chat budget")
	}
	start := time.Now()
	host := newHost(1000, 900, chatView(chatMsgs(), true))
	host.frame()
	got := profile.Budget{Startup: time.Since(start)}
	for range 20 {
		host.frame()
	}
	const frames = 100
	got.Allocations = uint64(testing.AllocsPerRun(frames, host.frame))
	start = time.Now()
	for range frames {
		host.frame()
	}
	got.Frame = time.Since(start) / frames
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	got.HeapBytes = stats.HeapAlloc
	runtime.KeepAlive(host)
	limit := profile.Budget{Startup: 500 * time.Millisecond, Frame: time.Second / 60, HeapBytes: 128 << 20, Allocations: 1000}
	t.Logf("chat budget measurements %+v", got)
	if err := limit.Check(got); err != nil {
		t.Fatal(err)
	}
}
