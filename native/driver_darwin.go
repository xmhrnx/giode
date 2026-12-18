//go:build darwin && cgo

package native

/*
#cgo CFLAGS: -fmodules -fobjc-arc -x objective-c
#cgo LDFLAGS: -framework MapKit -framework PDFKit -framework AVFoundation -framework AVKit -framework QuartzCore
#include <stdint.h>
#include <stdlib.h>
void *gn_apple_create(uintptr_t,uint64_t,const char*);
void gn_apple_close(void*);
void gn_apple_focus(void*);
uintptr_t gn_apple_handle(void*);
int gn_apple_apply(void*,const char*,int);
void gn_apple_place(void*,double,double,double,double,double,double,double,double);
*/
import "C"

import (
	"encoding/json"
	"unsafe"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

type appleControl struct {
	h   platform.Host
	ptr unsafe.Pointer
}

func openDriver(h platform.Host, kind string, id uint64) (driver, error) {
	parent := h.NativeHandle()
	if parent == 0 {
		return nil, platform.ErrNotSupported
	}
	d := &appleControl{h: h}
	k := C.CString(kind)
	defer C.free(unsafe.Pointer(k))
	h.RunOnWindow(func() { d.ptr = C.gn_apple_create(C.uintptr_t(parent), C.uint64_t(id), k) })
	if d.ptr == nil {
		return nil, platform.ErrNotSupported
	}
	return d, nil
}

func (d *appleControl) apply(p propertiesState, write bool) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	raw := C.CString(string(data))
	defer C.free(unsafe.Pointer(raw))
	var set C.int
	if write {
		set = 1
	}
	d.h.RunOnWindow(func() {
		if C.gn_apple_apply(d.ptr, raw, set) == 0 {
			err = platform.ErrNotSupported
		}
	})
	return err
}

func (d *appleControl) place(b Bounds) {
	dp := func(v int) C.double { return C.double(float64(v) / float64(b.Scale)) }
	r, c := b.Frame, b.Clip
	off := r.Min.Sub(c.Min)
	d.h.RunOnWindow(func() {
		C.gn_apple_place(d.ptr, dp(c.Min.X), dp(c.Min.Y), dp(c.Dx()), dp(c.Dy()),
			dp(off.X), dp(off.Y), dp(r.Dx()), dp(r.Dy()))
	})
}
func (d *appleControl) handle(f func(uintptr)) error {
	d.h.RunOnWindow(func() { f(uintptr(C.gn_apple_handle(d.ptr))) })
	return nil
}
func (d *appleControl) focus() error {
	d.h.RunOnWindow(func() { C.gn_apple_focus(d.ptr) })
	return nil
}
func (d *appleControl) close() { d.h.RunOnWindow(func() { C.gn_apple_close(d.ptr) }) }

//export giodeAppleControlEvent
func giodeAppleControlEvent(id C.uint64_t, text *C.char) { notify(uint64(id), C.GoString(text)) }
