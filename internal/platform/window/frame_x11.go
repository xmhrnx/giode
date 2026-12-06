//go:build linux && !android && !nox11

package window

/*
#cgo LDFLAGS: -lX11
#include <stdlib.h>
#include <string.h>
#include <X11/Xlib.h>
#include <X11/Xatom.h>

// giodeThemeVariant sets _GTK_THEME_VARIANT, which GNOME's window
// manager (and others drawing GTK-themed frames) read to draw a dark or
// light title bar; an empty variant removes it.
static void giodeThemeVariant(Display *dpy, Window w, const char *variant) {
	Atom a = XInternAtom(dpy, "_GTK_THEME_VARIANT", False);
	if (variant[0] == 0) {
		XDeleteProperty(dpy, w, a);
	} else {
		Atom utf8 = XInternAtom(dpy, "UTF8_STRING", False);
		XChangeProperty(dpy, w, a, utf8, 8, PropModeReplace, (const unsigned char *)variant, strlen(variant));
	}
	XFlush(dpy);
}
*/
import "C"

import (
	"unsafe"

	"gioui.org/app"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

// ApplyFrame asks the window manager for a light or dark frame; X11 has
// no colors, backdrops or corners to set. Wayland's frames are the
// compositor's, or Gio's own.
func ApplyFrame(h platform.Host, f FrameStyle, systemDark bool) {
	x, ok := h.NativeView().(app.X11ViewEvent)
	if !ok || x.Display == nil || x.Window == 0 {
		return
	}
	variant := [...]string{"", "light", "dark"}[f.Dark%3]
	cs := C.CString(variant)
	defer C.free(unsafe.Pointer(cs))
	C.giodeThemeVariant((*C.Display)(x.Display), C.Window(x.Window), cs)
}

// FrameNeedsRefresh is macOS's.
const FrameNeedsRefresh = false
