// Package sensors reads device motion and orientation.
package sensors

import (
	"context"
	"time"
)

type Kind string

const (
	Accelerometer Kind = "acceleration"
	Gyroscope     Kind = "rotation"
	Orientation   Kind = "orientation"
	Compass       Kind = "compass"
)

// Sample uses m/s² for acceleration and degrees for angles and degrees/s
// for angular rates. Compass heading is in X.
type Sample struct {
	X, Y, Z float64
	At      time.Time
	Err     error
}

func Watch(ctx context.Context, kind Kind, period time.Duration) <-chan Sample {
	if period <= 0 {
		period = time.Second / 30
	}
	out := make(chan Sample)
	go func() {
		defer close(out)
		for ctx.Err() == nil {
			s, err := Read(ctx, kind)
			s.Err = err
			select {
			case <-ctx.Done():
				return
			case out <- s:
			}
			if err != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(period):
			}
		}
	}()
	return out
}
