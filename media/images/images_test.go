package images

import (
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
)

func TestLoad(t *testing.T) {
	var hits atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		png.Encode(w, image.NewRGBA(image.Rect(0, 0, 120, 60)))
	}))
	defer s.Close()
	opt := Options{MemoryBytes: 1000, Dir: t.TempDir()}
	cache := New(opt)
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			im, err := cache.Load(t.Context(), s.URL, image.Pt(20, 20))
			if err != nil || im.Bounds().Size() != image.Pt(20, 10) {
				t.Error(im, err)
			}
		})
	}
	wg.Wait()
	if _, err := New(opt).Load(t.Context(), s.URL, image.Pt(10, 0)); err != nil || hits.Load() != 1 {
		t.Fatal(err, hits.Load())
	}
	opt.MaxPixels = 10
	if _, err := New(opt).Load(t.Context(), s.URL, image.Point{}); err == nil {
		t.Fatal("expected size limit")
	}
}
