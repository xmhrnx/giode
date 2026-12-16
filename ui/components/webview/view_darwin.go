//go:build darwin && cgo

package webview

/*
#cgo CFLAGS: -fmodules -fobjc-arc -x objective-c
#cgo LDFLAGS: -framework WebKit
#include <stdint.h>
#include <stdlib.h>
void *giodeWKNew(uintptr_t, uint64_t);
void giodeWKPlace(void *, double, double, double, double);
void giodeWKCommand(void *, int, const char *);
void giodeWKClose(void *);
void giodeWKEval(void *, const char *, uintptr_t);
*/
import "C"

import (
	"errors"
	"image"
	"runtime/cgo"
	"unsafe"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

type wkView struct {
	host platform.Host
	id   uint64
	ptr  unsafe.Pointer
}

func newDriver(h platform.Host, emit func(event)) (driver, error) {
	parent := h.NativeHandle()
	if parent == 0 {
		return nil, platform.ErrNotSupported
	}
	v := &wkView{host: h, id: listen(emit)}
	h.RunOnWindow(func() { v.ptr = C.giodeWKNew(C.uintptr_t(parent), C.uint64_t(v.id)) })
	if v.ptr == nil {
		listeners.Delete(v.id)
		return nil, errors.New("webview: WKWebView creation failed")
	}
	return v, nil
}

func (v *wkView) place(r image.Rectangle, scale float32) {
	dp := func(px int) C.double { return C.double(float64(px) / float64(scale)) }
	v.host.RunOnWindow(func() { C.giodeWKPlace(v.ptr, dp(r.Min.X), dp(r.Min.Y), dp(r.Dx()), dp(r.Dy())) })
}

func (v *wkView) command(op action, value string) error {
	str := C.CString(value)
	defer C.free(unsafe.Pointer(str))
	v.host.RunOnWindow(func() { C.giodeWKCommand(v.ptr, C.int(op), str) })
	return nil
}

func (v *wkView) close() {
	listeners.Delete(v.id)
	v.host.RunOnWindow(func() { C.giodeWKClose(v.ptr) })
}

//export giodeWKEvent
func giodeWKEvent(id C.uint64_t, kind C.int, text *C.char) {
	e := event{url: C.GoString(text), loaded: kind == 1}
	if kind == 2 {
		e.err = errors.New(e.url)
	}
	notify(uint64(id), e)
}

func (v *wkView) evaluate(script string, done func(string, error)) error {
	str := C.CString(script)
	defer C.free(unsafe.Pointer(str))
	v.host.RunOnWindow(func() { C.giodeWKEval(v.ptr, str, C.uintptr_t(cgo.NewHandle(done))) })
	return nil
}

//export giodeWKScriptResult
func giodeWKScriptResult(token C.uintptr_t, text, failure *C.char) {
	handle := cgo.Handle(token)
	defer handle.Delete()
	done := handle.Value().(func(string, error))
	if failure != nil {
		done("", errors.New(C.GoString(failure)))
		return
	}
	done(C.GoString(text), nil)
}
