//go:build linux && !android && !nox11 && cgo

package webview

/*
#cgo LDFLAGS: -ldl -lX11
#include <stdint.h>
#include <stdlib.h>
const char *giode_gtk_init(void);
void giode_gtk_run(void);
void giode_gtk_post(uintptr_t job);
void *giode_web_create(unsigned long parent, uint64_t token);
void giode_web_place(void *view, int x, int y, int width, int height);
void giode_web_command(void *view, int op, char *value);
void giode_web_close(void *view);
void giode_web_eval(void *view, const char *script, uintptr_t reply);
*/
import "C"

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"runtime/cgo"
	"sync"
	"unsafe"

	"gioui.org/app"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

// GTK owns its default context on one OS thread. WebKitGTK is loaded only
// when the first browser is mounted, so builds need no WebKit headers.
var startGTK = sync.OnceValue(func() error {
	ready := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		if msg := C.giode_gtk_init(); msg != nil {
			ready <- fmt.Errorf("webview: %s: %w", C.GoString(msg), platform.ErrNotSupported)
			return
		}
		ready <- nil
		C.giode_gtk_run()
	}()
	return <-ready
})

func onGTK(f func()) {
	C.giode_gtk_post(C.uintptr_t(cgo.NewHandle(f)))
}

//export giodeGTKJob
func giodeGTKJob(id C.uintptr_t) {
	job := cgo.Handle(id)
	defer job.Delete()
	job.Value().(func())()
}

//export giodeGTKEvent
func giodeGTKEvent(id C.uint64_t, kind C.int, text *C.char) {
	e := event{url: C.GoString(text), loaded: kind == 1}
	if kind == 2 {
		e.err = errors.New(e.url)
	}
	notify(uint64(id), e)
}

type gtkView struct {
	id  uint64
	ptr unsafe.Pointer // GTK thread only
}

func newDriver(h platform.Host, emit func(event)) (driver, error) {
	x, ok := h.NativeView().(app.X11ViewEvent)
	if !ok || x.Window == 0 {
		return nil, fmt.Errorf("webview: WebKitGTK needs X11 or XWayland (build with -tags nowayland): %w", platform.ErrNotSupported)
	}
	if err := startGTK(); err != nil {
		return nil, err
	}
	v := &gtkView{id: listen(emit)}
	onGTK(func() {
		v.ptr = C.giode_web_create(C.ulong(x.Window), C.uint64_t(v.id))
		if v.ptr == nil {
			notify(v.id, event{err: errors.New("webview: cannot attach GTK to the X11 window")})
		}
	})
	return v, nil
}

func (v *gtkView) place(r image.Rectangle, _ float32) {
	onGTK(func() {
		if v.ptr != nil {
			C.giode_web_place(v.ptr, C.int(r.Min.X), C.int(r.Min.Y), C.int(r.Dx()), C.int(r.Dy()))
		}
	})
}

func (v *gtkView) command(op action, value string) error {
	onGTK(func() {
		if v.ptr == nil {
			return
		}
		str := C.CString(value)
		defer C.free(unsafe.Pointer(str))
		C.giode_web_command(v.ptr, C.int(op), str)
	})
	return nil
}

func (v *gtkView) close() {
	listeners.Delete(v.id)
	onGTK(func() {
		if v.ptr != nil {
			C.giode_web_close(v.ptr)
			v.ptr = nil
		}
	})
}

func (v *gtkView) evaluate(script string, done func(string, error)) error {
	onGTK(func() {
		if v.ptr == nil {
			done("", ErrDetached)
			return
		}
		str := C.CString(script)
		defer C.free(unsafe.Pointer(str))
		C.giode_web_eval(v.ptr, str, C.uintptr_t(cgo.NewHandle(done)))
	})
	return nil
}

//export giodeGTKScriptResult
func giodeGTKScriptResult(token C.uintptr_t, text, failure *C.char) {
	handle := cgo.Handle(token)
	defer handle.Delete()
	done := handle.Value().(func(string, error))
	if failure != nil {
		done("", errors.New(C.GoString(failure)))
		return
	}
	done(C.GoString(text), nil)
}
