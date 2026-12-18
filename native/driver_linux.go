//go:build linux && !android && !nox11 && cgo

package native

/*
#cgo LDFLAGS: -ldl -lX11
#include <stdint.h>
#include <stdlib.h>
void *gn_create(unsigned long, const char*, uint64_t);
void gn_option(void*,const char*);
void gn_apply(void*,const char*,const char*,const char*,const char*,int,const char*,double,int);
void gn_place(void*, int,int,int,int,int,int,int,int);
void gn_focus(void*);
uintptr_t gn_handle(void*);
void gn_close(void*);
*/
import "C"

import (
	"fmt"
	"unsafe"

	"gioui.org/app"
	"github.com/xmhrnx/giode/v2/internal/gtkthread"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

type gtkControl struct{ ptr unsafe.Pointer }

func openDriver(h platform.Host, kind string, id uint64) (driver, error) {
	parent, ok := h.NativeView().(app.X11ViewEvent)
	if !ok || parent.Window == 0 {
		return nil, platform.ErrNotSupported
	}
	// Stock Gio destroys the X11 parent before the app can unmount GTK.
	// A foreign GTK window still drawing at that point causes a fatal X error.
	safe, ok := any(parent).(interface{ GiodeChildViews() bool })
	if !ok || !safe.GiodeChildViews() {
		return nil, fmt.Errorf("native: build with the current Giode CLI for X11 child windows: %w", platform.ErrNotSupported)
	}
	if err := gtkthread.Start(); err != nil {
		return nil, err
	}
	d := new(gtkControl)
	gtkthread.Run(func() {
		k := C.CString(kind)
		defer C.free(unsafe.Pointer(k))
		d.ptr = C.gn_create(C.ulong(parent.Window), k, C.uint64_t(id))
	})
	if d.ptr == nil {
		return nil, platform.ErrNotSupported
	}
	return d, nil
}

//export giodeControlEvent
func giodeControlEvent(id C.uint64_t, text *C.char) { notify(uint64(id), C.GoString(text)) }

func (d *gtkControl) apply(p propertiesState, value bool) error {
	gtkthread.Run(func() {
		var strings []*C.char
		str := func(s string) *C.char { v := C.CString(s); strings = append(strings, v); return v }
		defer func() {
			for _, s := range strings {
				C.free(unsafe.Pointer(s))
			}
		}()
		if p.Kind == "select" || p.Kind == "segments" {
			C.gn_option(d.ptr, nil)
			for _, o := range p.Options {
				C.gn_option(d.ptr, str(o))
			}
			value = true
		}
		var v *C.char
		if value {
			v = str(p.Value)
		}
		var disabled, dark C.int
		if p.Disabled {
			disabled = 1
		}
		if p.Dark {
			dark = 1
		}
		C.gn_apply(d.ptr, str(p.Label), str(p.Placeholder), v, str(p.AccessibilityLabel),
			disabled, str(p.Accent), C.double(p.FontSize), dark)
	})
	return nil
}

func (d *gtkControl) place(b Bounds) {
	r, c := b.Frame, b.Clip
	gtkthread.Run(func() {
		C.gn_place(d.ptr, C.int(c.Min.X), C.int(c.Min.Y), C.int(c.Dx()), C.int(c.Dy()),
			C.int(r.Min.X-c.Min.X), C.int(r.Min.Y-c.Min.Y), C.int(r.Dx()), C.int(r.Dy()))
	})
}
func (d *gtkControl) handle(f func(uintptr)) error {
	gtkthread.Run(func() { f(uintptr(C.gn_handle(d.ptr))) })
	return nil
}
func (d *gtkControl) focus() error { gtkthread.Run(func() { C.gn_focus(d.ptr) }); return nil }
func (d *gtkControl) close()       { gtkthread.Run(func() { C.gn_close(d.ptr) }) }
