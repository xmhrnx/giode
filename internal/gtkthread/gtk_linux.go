//go:build linux && !android && !nox11 && cgo

// Package gtkthread owns the single GLib main context used by optional X11 views.
package gtkthread

/*
#cgo LDFLAGS: -ldl
#include <stdint.h>
const char *giode_gtk_start(void);
void giode_gtk_run(void);
void giode_gtk_post(uintptr_t);
*/
import "C"
import (
	"fmt"
	"runtime"
	"runtime/cgo"
	"sync"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

var Start = sync.OnceValue(func() error {
	ready := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		if msg := C.giode_gtk_start(); msg != nil {
			ready <- fmt.Errorf("GTK: %s: %w", C.GoString(msg), platform.ErrNotSupported)
			return
		}
		ready <- nil
		C.giode_gtk_run()
	}()
	return <-ready
})

// Post schedules f after GTK startup.
func Post(f func()) { C.giode_gtk_post(C.uintptr_t(cgo.NewHandle(f))) }

// Run waits for f on the GTK thread. Call only from the Giode goroutine.
func Run(f func()) {
	done := make(chan struct{})
	Post(func() { defer close(done); f() })
	<-done
}

//export giodeGTKJob
func giodeGTKJob(id C.uintptr_t) {
	job := cgo.Handle(id)
	defer job.Delete()
	job.Value().(func())()
}
