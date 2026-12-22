// Package connectivity monitors network interfaces without contacting a
// third party. Use Reachable to check a particular application's service.
package connectivity

import (
	"context"
	"net/http"
	"time"
)

type Status struct {
	Online, Metered, MeteredKnown bool
	Type                          string
}

func Reachable(ctx context.Context, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return false
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode < 500
}

// Watch sends an initial status and changes. Slow consumers receive the latest.
func Watch(ctx context.Context, period time.Duration) <-chan Status {
	if period <= 0 {
		period = 2 * time.Second
	}
	out := make(chan Status, 1)
	go func() {
		defer close(out)
		t := time.NewTicker(period)
		defer t.Stop()
		prev := Current()
		out <- prev
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				s := Current()
				if s != prev {
					prev = s
					select {
					case <-out:
					default:
					}
					out <- s
				}
			}
		}
	}()
	return out
}
