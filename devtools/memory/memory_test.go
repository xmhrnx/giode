package memory

import (
	"strings"
	"sync"
	"testing"
)

func TestTrackSlice(t *testing.T) {
	type pixels []uint32
	TrackSlice("preview", make(pixels, 2, 17))
	defer TrackBytes("preview", 0)
	got := Snapshot()
	if !Enabled {
		if len(got) != 0 {
			t.Fatal("tracking enabled in a normal build")
		}
		return
	}
	if len(got) != 1 || got[0].Bytes != 68 || !strings.HasSuffix(got[0].Function, ".TestTrackSlice") || !strings.HasSuffix(got[0].File, "memory_test.go") || got[0].Line == 0 {
		t.Fatalf("caller or capacity lost: %+v", got)
	}
	TrackBytes("preview", 123)
	if v := Snapshot(); len(v) != 1 || v[0].Bytes != 123 {
		t.Fatal(v)
	}
	TrackBytes("preview", 0)
	if len(Snapshot()) != 0 {
		t.Fatal("counter retained")
	}
}

func TestConcurrentMeasurements(t *testing.T) {
	var group sync.WaitGroup
	for range 5 {
		group.Go(func() {
			for i := range 100 {
				TrackBytes("last", int64(i))
				_ = Snapshot()
			}
		})
	}
	group.Wait()
	defer TrackBytes("last", 0)
	if got := Snapshot(); Enabled && (len(got) != 1 || got[0].Bytes != 99) {
		t.Fatal(got)
	}
}
