// Package location reads a position from an authorized system location service.
package location

import (
	"context"
	"time"
)

type Position struct {
	Latitude, Longitude, Accuracy float64
	Time                          time.Time
}
type Result struct {
	Position
	Err error
}

// Watch polls the location service, stopping on error or cancellation.
func Watch(ctx context.Context, interval time.Duration) <-chan Result {
	out := make(chan Result)
	if interval <= 0 {
		interval = 5 * time.Second
	}
	go func() {
		defer close(out)
		for ctx.Err() == nil {
			p, err := Current(ctx)
			select {
			case out <- Result{p, err}:
			case <-ctx.Done():
				return
			}
			if err != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
			}
		}
	}()
	return out
}
