package profile

import (
	"sync"
	"testing"
)

func TestRecording(t *testing.T) {
	idle := Enter("idle", "")
	r := Start()
	idle.Leave()
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 1000 {
				Enter("work", "a.go:3").Leave()
			}
		})
	}
	wg.Wait()
	stale := Enter("slow", "")
	r.Stop()
	next := Start()
	defer next.Stop()
	stale.Leave()
	n, f, _ := r.Snapshot(false)
	if n != 4000 || len(f) != 1 || f[0].Count != 4000 || f[0].Peak > f[0].Total {
		t.Fatal(n, f)
	}
	_, _, h := r.Snapshot(true)
	if len(h) != historySize || h[0].Name != "work" {
		t.Fatal(len(h))
	}
	if n, _, _ := next.Snapshot(false); n != 0 {
		t.Fatal(n)
	}
}
