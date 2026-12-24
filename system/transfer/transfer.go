// Package transfer handles cancellable downloads and uploads. Run operations
// in a goroutine or register a job with system/background.
package transfer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type Progress struct {
	Done, Total int64
	Attempt     int
}
type Manager struct {
	Client   *http.Client
	Retries  int
	Progress func(Progress)
}

func (m Manager) run(ctx context.Context, fn func(*http.Client, int) error) error {
	c := m.Client
	if c == nil {
		c = http.DefaultClient
	}
	for i := 0; ; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := fn(c, i+1)
		if err == nil || i >= m.Retries {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second << min(i, 5)):
		}
	}
}

type counter struct {
	io.Reader
	p      Progress
	report func(Progress)
}

func (c *counter) Read(b []byte) (int, error) {
	n, err := c.Reader.Read(b)
	c.p.Done += int64(n)
	if n > 0 && c.report != nil {
		c.report(c.p)
	}
	return n, err
}

// Download writes to path.part and atomically renames a complete download.
// A strong ETag and resource URL must match to reuse partial data.
func (m Manager) Download(ctx context.Context, url, path string) error {
	tmp := path + ".part"
	return m.run(ctx, func(client *http.Client, attempt int) error {
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return err
		}
		// Keep the file bytes and HTTP byte offsets in the same encoding.
		req.Header.Set("Accept-Encoding", "identity")
		var start int64
		partial := false
		meta, _ := os.ReadFile(tmp + ".etag")
		if u, tag, ok := strings.Cut(string(meta), "\n"); ok && u == url && strings.HasPrefix(tag, "\"") {
			if st, err := os.Stat(tmp); err == nil && st.Size() > 0 {
				start, partial = st.Size(), true
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-", start))
				req.Header.Set("If-Range", tag)
			}
		}
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		if res.StatusCode == http.StatusRequestedRangeNotSatisfiable && partial {
			// Nothing follows the partial data: the last download stopped
			// before its rename. Start over rather than fail every time.
			res.Body.Close()
			os.Remove(tmp + ".etag")
			start = 0
			req.Header.Del("Range")
			req.Header.Del("If-Range")
			if res, err = client.Do(req); err != nil {
				return err
			}
		}
		defer res.Body.Close()
		flags := os.O_CREATE | os.O_WRONLY
		total := res.ContentLength
		switch res.StatusCode {
		case 206:
			if tag := res.Header.Get("ETag"); tag != "" && tag != req.Header.Get("If-Range") {
				return errors.New("transfer: entity changed during resume")
			}
			var lo, hi int64
			if _, err = fmt.Sscanf(res.Header.Get("Content-Range"), "bytes %d-%d/%d", &lo, &hi, &total); err != nil || lo != start || hi != total-1 || hi < lo || start == 0 {
				return errors.New("transfer: inconsistent byte range")
			}
			if res.ContentLength >= 0 && res.ContentLength != total-start {
				return errors.New("transfer: inconsistent partial response length")
			}
			flags |= os.O_APPEND
		case 200:
			start = 0
			flags |= os.O_TRUNC
		default:
			return errors.New(res.Status)
		}
		f, err := os.OpenFile(tmp, flags, 0600)
		if err != nil {
			return err
		}
		if start == 0 {
			if err = os.WriteFile(tmp+".etag", []byte(url+"\n"+res.Header.Get("ETag")), 0600); err != nil {
				f.Close()
				return err
			}
		}
		n, err := io.Copy(f, &counter{res.Body, Progress{start, total, attempt}, m.Progress})
		if err = errors.Join(err, f.Close()); err != nil {
			return err
		}
		if total >= 0 && start+n != total {
			return io.ErrUnexpectedEOF
		}
		if err = os.Rename(tmp, path); err != nil {
			return err
		}
		os.Remove(tmp + ".etag")
		return nil
	})
}

// Upload resumes an existing tus 1.0 resource. The caller creates the
// resource and retains its URL across restarts. Chunks are at most 1 MiB.
func (m Manager) Upload(ctx context.Context, url, path string) error {
	return m.run(ctx, func(client *http.Client, attempt int) error {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil {
			return err
		}
		request := func(method string, offset, length int64) (int64, error) {
			var body io.Reader
			if method == "PATCH" {
				body = io.NewSectionReader(f, offset, length)
			}
			req, err := http.NewRequestWithContext(ctx, method, url, body)
			if err != nil {
				return 0, err
			}
			req.Header.Set("Tus-Resumable", "1.0.0")
			if body != nil {
				req.ContentLength = length
				req.Header.Set("Upload-Offset", strconv.FormatInt(offset, 10))
				req.Header.Set("Content-Type", "application/offset+octet-stream")
			}
			res, err := client.Do(req)
			if err != nil {
				return 0, err
			}
			defer res.Body.Close()
			if res.StatusCode/100 != 2 {
				return 0, errors.New(res.Status)
			}
			return strconv.ParseInt(res.Header.Get("Upload-Offset"), 10, 64)
		}
		offset, err := request("HEAD", 0, 0)
		if err != nil {
			return err
		}
		if offset < 0 || offset > st.Size() {
			return errors.New("transfer: invalid server offset")
		}
		for offset < st.Size() {
			size := min(st.Size()-offset, 1<<20)
			next, err := request("PATCH", offset, size)
			if err != nil {
				return err
			}
			if next != offset+size {
				return errors.New("transfer: wrong upload acknowledgement")
			}
			offset = next
			if m.Progress != nil {
				m.Progress(Progress{offset, st.Size(), attempt})
			}
		}
		return nil
	})
}
