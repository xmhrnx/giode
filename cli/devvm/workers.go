package devvm

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/traefik/yaegi/interp"
	"github.com/xmhrnx/giode/v2"
)

// ErrStartup tells the CLI that the host has not opened a window and the
// project can be retried with the native development builder.
var ErrStartup = errors.New("cannot start interpreted app")

type uiHost interface {
	Post(func())
	Invalidate()
}

// Each interpreted app owns a lifetime. Queued work belongs to that app,
// even when a new app takes over the same native window.
type window struct {
	cfg  giode.Config
	view func() giode.Element

	cancel  context.CancelFunc
	ready   chan error
	stopped chan struct{}

	mu     sync.Mutex
	host   uiHost
	queued []func()
}

func (w *window) Run(view func() giode.Element) error {
	w.view = view
	w.ready <- nil
	<-w.stopped
	return nil
}

func (w *window) stop() {
	if w == nil {
		return
	}
	w.cancel()
	<-w.stopped
	w.mu.Lock()
	w.host = nil
	w.queued = nil
	w.mu.Unlock()
}

// Sleep is a native call, so Yaegi cannot interrupt it on its own.
func (w *window) sleep(d time.Duration) {
	select {
	case <-time.After(d):
	case <-w.stopped:
	}
}

func (w *window) attach(host uiHost) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.host = host
	for _, fn := range w.queued {
		host.Post(fn)
	}
	w.queued = nil
}

func (w *window) Post(fn func()) {
	w.mu.Lock()
	defer w.mu.Unlock()
	select {
	case <-w.stopped:
		return
	default:
	}
	run := func() {
		select {
		case <-w.stopped:
		default:
			fn()
		}
	}
	if w.host == nil {
		w.queued = append(w.queued, run)
		return
	}
	w.host.Post(run)
}

func (w *window) Invalidate() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.host != nil {
		w.host.Invalidate()
	}
}

// EvalWithContext only interrupts interpreted loops and channel operations
// while the evaluation is still running. Keep the driver alive through Run,
// including failed starts where init may already have launched workers.
func (w *window) start(i *interp.Interpreter, entry string) error {
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	// Startup can finish concurrently with the timeout. Never leave the
	// interpreter blocked sending its result after the caller has left.
	w.ready = make(chan error, 1)
	w.stopped = make(chan struct{})
	start := func() {
		err := evalApp(i, entry)
		select {
		case <-w.stopped:
			return
		default:
		}
		if err == nil {
			err = errors.New("expected main to call giode.New(...).Run(view)")
		}
		w.ready <- err
		<-w.stopped
	}
	err := i.Use(interp.Exports{
		"giode.dev/driver/driver": {"Start": reflect.ValueOf(start)},
		"time/time":               {"Sleep": reflect.ValueOf(w.sleep)},
	})
	if err != nil {
		cancel()
		return err
	}
	go func() {
		defer close(w.stopped)
		_, err := i.EvalWithContext(ctx, `package main
import "giode.dev/driver"
func main(){ driver.Start() }`)
		if ctx.Err() == nil {
			w.ready <- fmt.Errorf("VM driver: %w", err)
		}
	}()
	select {
	case err = <-w.ready:
	case <-time.After(10 * time.Second):
		err = errors.New("timed out waiting for app.Run")
	}
	if err != nil {
		w.stop()
	}
	return err
}

func evalApp(i *interp.Interpreter, entry string) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("starting app: %v", p)
		}
	}()
	_, err = i.EvalPath(entry)
	return err
}
