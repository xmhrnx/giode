// Package images loads and downsamples remote images. A Cache is safe for
// concurrent use. Returned images are shared and must be treated as immutable.
package images

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

type Options struct {
	Client                                         *http.Client
	Dir                                            string
	MemoryBytes, DiskBytes, MaxDownload, MaxPixels int64
	TTL                                            time.Duration
}
type Cache struct {
	opt     Options
	mu      sync.Mutex
	disk    sync.Mutex
	used    int64
	entries map[request]*entry
	jobs    map[request]*job
	slots   chan struct{}
}
type request struct {
	url  string
	size image.Point
}
type entry struct {
	im            *image.RGBA
	used, expires time.Time
}
type job struct {
	done    chan struct{}
	im      *image.RGBA
	err     error
	cancel  context.CancelFunc
	waiters int
}

func New(opt Options) *Cache {
	if opt.Client == nil {
		opt.Client = http.DefaultClient
	}
	if opt.MemoryBytes == 0 {
		opt.MemoryBytes = 32 << 20
	}
	if opt.DiskBytes == 0 {
		opt.DiskBytes = 128 << 20
	}
	if opt.MaxDownload == 0 {
		opt.MaxDownload = 16 << 20
	}
	if opt.MaxPixels == 0 {
		opt.MaxPixels = 24_000_000
	}
	if opt.TTL == 0 {
		opt.TTL = time.Hour
	}
	return &Cache{opt: opt, entries: map[request]*entry{}, jobs: map[request]*job{}, slots: make(chan struct{}, 2)}
}

// Load fits the image inside bounds without upscaling. Zero means unbounded.
func (c *Cache) Load(ctx context.Context, url string, bounds image.Point) (image.Image, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	k := request{url, bounds}
	c.mu.Lock()
	if e := c.entries[k]; e != nil {
		if time.Now().Before(e.expires) {
			e.used = time.Now()
			c.mu.Unlock()
			return e.im, nil
		}
		c.drop(k)
	}
	j := c.jobs[k]
	if j == nil {
		worker, cancel := context.WithCancel(context.WithoutCancel(ctx))
		j = &job{done: make(chan struct{}), cancel: cancel}
		c.jobs[k] = j
		go c.work(worker, k, j)
	}
	j.waiters++
	c.mu.Unlock()
	select {
	case <-j.done:
		if j.err != nil {
			return nil, j.err
		}
		return j.im, nil
	case <-ctx.Done():
		c.mu.Lock()
		j.waiters--
		if j.waiters == 0 && c.jobs[k] == j {
			delete(c.jobs, k)
			j.cancel()
		}
		c.mu.Unlock()
		return nil, ctx.Err()
	}
}
func (c *Cache) drop(k request) { c.used -= int64(len(c.entries[k].im.Pix)); delete(c.entries, k) }
func (c *Cache) work(ctx context.Context, k request, j *job) {
	defer j.cancel()
	defer close(j.done)
	select {
	case c.slots <- struct{}{}:
		j.im, j.err = c.fetch(ctx, k)
		<-c.slots
	case <-ctx.Done():
		j.err = ctx.Err()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.jobs[k] != j {
		return
	}
	delete(c.jobs, k)
	if j.err != nil {
		return
	}
	size := int64(len(j.im.Pix))
	if size > c.opt.MemoryBytes {
		return
	}
	for c.used+size > c.opt.MemoryBytes {
		var oldest request
		for key, e := range c.entries {
			if c.entries[oldest] == nil || e.used.Before(c.entries[oldest].used) {
				oldest = key
			}
		}
		c.drop(oldest)
	}
	c.entries[k] = &entry{j.im, time.Now(), time.Now().Add(c.opt.TTL)}
	c.used += size
}
func (c *Cache) fetch(ctx context.Context, k request) (*image.RGBA, error) {
	name := filepath.Join(c.opt.Dir, fmt.Sprintf("giode-%x.img", sha256.Sum256([]byte(k.url))))
	if c.opt.Dir != "" && c.opt.DiskBytes > 0 {
		if st, err := os.Stat(name); err == nil && time.Since(st.ModTime()) < c.opt.TTL && st.Size() <= c.opt.MaxDownload {
			if b, err := os.ReadFile(name); err == nil {
				if im, err := c.decode(b, k.size); err == nil {
					return im, nil
				}
			}
		}
	}
	req, err := http.NewRequestWithContext(ctx, "GET", k.url, nil)
	if err != nil {
		return nil, err
	}
	res, err := c.opt.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("images: %s", res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, c.opt.MaxDownload+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > c.opt.MaxDownload {
		return nil, errors.New("images: download limit exceeded")
	}
	im, err := c.decode(b, k.size)
	if err == nil && c.opt.Dir != "" && int64(len(b)) <= c.opt.DiskBytes {
		c.store(name, b)
	}
	return im, err
}
func (c *Cache) decode(b []byte, size image.Point) (*image.RGBA, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width) > c.opt.MaxPixels/int64(cfg.Height) {
		return nil, errors.New("images: pixel limit exceeded")
	}
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	return Thumbnail(im, size), nil
}
func Thumbnail(im image.Image, bounds image.Point) *image.RGBA {
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	if bounds.X > 0 && w > bounds.X {
		h = max(1, h*bounds.X/w)
		w = bounds.X
	}
	if bounds.Y > 0 && h > bounds.Y {
		w = max(1, w*bounds.Y/h)
		h = bounds.Y
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), im, im.Bounds(), draw.Src, nil)
	return dst
}
func (c *Cache) store(name string, b []byte) {
	c.disk.Lock()
	defer c.disk.Unlock()
	if os.MkdirAll(c.opt.Dir, 0700) != nil {
		return
	}
	f, err := os.CreateTemp(c.opt.Dir, ".image-*")
	if err != nil {
		return
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if f.Close() != nil || err != nil || os.Rename(f.Name(), name) != nil {
		return
	}
	files, _ := filepath.Glob(filepath.Join(c.opt.Dir, "giode-*.img"))
	var items []os.FileInfo
	var used int64
	for _, p := range files {
		if info, err := os.Lstat(p); err == nil && info.Mode().IsRegular() {
			items = append(items, info)
			used += info.Size()
		}
	}
	slices.SortFunc(items, func(a, b os.FileInfo) int { return a.ModTime().Compare(b.ModTime()) })
	for _, info := range items {
		if used <= c.opt.DiskBytes {
			break
		}
		if os.Remove(filepath.Join(c.opt.Dir, info.Name())) == nil {
			used -= info.Size()
		}
	}
}
