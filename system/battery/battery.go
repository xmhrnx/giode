// Package battery reports battery capacity and external power state.
package battery

import (
	"context"
	"time"
)

type Status struct {
	Level                               float64 // from 0 to 1
	Charging, PowerSave, PowerSaveKnown bool
}
type Result struct {
	Status
	Err error
}

func Watch(ctx context.Context, interval time.Duration) <-chan Result {
	if interval <= 0 {
		interval = time.Minute
	}
	ch := make(chan Result, 1)
	go func() {
		defer close(ch)
		var last Status
		first := true
		for ctx.Err() == nil {
			s, err := Current(ctx)
			if first || s != last || err != nil {
				select {
				case ch <- Result{s, err}:
				case <-ctx.Done():
					return
				}
				last = s
				first = false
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
	return ch
}
