package giopatch

import "embed"

// TagHDR is the build tag of builds against patches with
// Window.GiodeSetHDR and GiodeTarget's color fields (revision 29 on).
const TagHDR = "giode_gio11"

// The files hdr adds to Gio, named .txt for Go to leave them alone here,
// and the color-management protocol's client code, made by wayland-scanner
// 1.22 from wayland-protocols' staging/color-management/color-management-v1.xml.
//
//go:embed files/hdr/*.txt files/wayland_color_management.h files/wayland_color_management.c
var hdrFiles embed.FS

func hdrFile(name string) string {
	b, err := hdrFiles.ReadFile("files/" + name)
	if err != nil {
		panic(err) // embedded
	}
	return string(b)
}

// hdr lets a window have a floating point, linear surface that shows more
// than SDR white, for an underlay's HDR video, and switch to and from it
// while it's open:
//
//   - Windows: a 16 bit float ANGLE surface, scRGB, through DirectComposition.
//   - macOS: a 64 bit float NSOpenGLContext in a window with EDR and
//     extended linear sRGB, in builds with the nometal tag.
//   - Wayland: a 16 bit float EGL surface, described with the
//     color-management protocol.
//
// Gio draws its UI in linear light to an sRGB texture and gamma-encodes it
// into a surface that doesn't do so itself. For these surfaces that last
// step passes on linear values scaled to SDR white. Everything else goes
// the way it did: windows not asking for HDR run none of this but the
// checks for it.
var hdr = []patch{
	{file: "app/giode_hdr.go", new: hdrFile("hdr/window.go.txt")},
	{file: "gpu/giode_hdr.go", new: hdrFile("hdr/gpu.go.txt")},
	{file: "gpu/internal/opengl/giode_hdr.go", new: hdrFile("hdr/opengl.go.txt")},
	{file: "internal/egl/giode_hdr.go", new: hdrFile("hdr/egl.go.txt")},
	{file: "app/giode_hdr_windows.go", new: hdrFile("hdr/egl_windows.go.txt")},
	{file: "app/giode_display_windows.go", new: hdrFile("hdr/display_windows.go.txt")},
	{file: "app/giode_hdr_wayland.go", new: hdrFile("hdr/egl_wayland.go.txt")},
	{file: "app/giode_color_wayland.go", new: hdrFile("hdr/color_wayland.go.txt")},
	{file: "app/giode_color_wayland.c", new: hdrFile("hdr/color_wayland.c.txt")},
	{file: "app/wayland_color_management.h", new: hdrFile("wayland_color_management.h")},
	{file: "app/wayland_color_management.c", new: hdrFile("wayland_color_management.c")},
	{file: "app/giode_hdr_macos.go", new: hdrFile("hdr/gl_macos.go.txt")},
	{file: "app/giode_hdr_macos.m", new: hdrFile("hdr/gl_macos.m.txt")},

	// The window: switching, falling back, and telling the underlay and
	// the renderer about the surface.
	{
		file: "app/giode_underlay.go",
		old: `	Handle        uintptr
	Width, Height int
}`,
		new: `	Handle        uintptr
	Width, Height int
	// HDR reports a floating point surface that takes linear values
	// brighter than SDR white.
	HDR bool
	// ColorSpace is 0 for sRGB, gamma-encoded, 1 for extended linear sRGB
	// with 1.0 at SDR white, 2 for scRGB: the same with 1.0 at 80 cd/m².
	ColorSpace int
	// SDRWhite and PeakBrightness are the display's, in cd/m², 0 when
	// unknown.
	SDRWhite, PeakBrightness float32
}`,
	},
	{
		file: "app/window.go",
		old: `	giodeClear giodeClear
`,
		new: `	giodeClear giodeClear
	giodeHDR   giodeHDRState
`,
	},
	{
		file: "app/window.go",
		old: `	defer signal()
	for {
		if w.gpu == nil && !w.nocontext {`,
		new: `	defer signal()
	for {
		// giode: a context made for the other kind of surface goes.
		w.giodeSwitchHDR()
		if w.gpu == nil && !w.nocontext {`,
	},
	{
		file: "app/window.go",
		old: `					// this frame and wait for the next.
					return nil
				}
				w.destroyGPU()`,
		new: `					// this frame and wait for the next.
					return nil
				}
				if w.giodeHDRFallback() {
					continue
				}
				w.destroyGPU()`,
	},
	{
		file: "app/window.go",
		old: `			if err := w.ctx.Lock(); err != nil {
				w.destroyGPU()`,
		new: `			if err := w.ctx.Lock(); err != nil {
				if w.giodeHDRFallback() {
					continue
				}
				w.destroyGPU()`,
	},
	{
		file: "app/window.go",
		old: `				w.ctx.Unlock()
				w.destroyGPU()
				return err
			}
			w.gpu = gpu`,
		new: `				w.ctx.Unlock()
				if w.giodeHDRFallback() {
					continue
				}
				w.destroyGPU()
				return err
			}
			w.gpu = gpu`,
	},
	{
		file: "app/window.go",
		old: `					sync = true
					continue
				}
				w.destroyGPU()`,
		new: `					sync = true
					continue
				}
				if w.giodeHDRFallback() {
					continue
				}
				w.destroyGPU()`,
	},
	{
		file: "app/window.go",
		old: `			err = w.ctx.Present()
			w.ctx.Unlock()
		}
		return err`,
		new: `			err = w.ctx.Present()
			w.ctx.Unlock()
		}
		if err != nil && w.giodeHDRPresentFailed() {
			return nil
		}
		return err`,
	},
	{
		file: "app/window.go",
		old: `	// giode: an underlay draws first, then the UI over it, uncleared.
	if f := giodeUnderlay; f != nil {
		target, err := w.ctx.RenderTarget()
		if err != nil {
			return err
		}
		f(giodeTarget(target, viewport))`,
		new: `	giodeSurface := w.giodePrepareOutput()
	// giode: an underlay draws first, then the UI over it, uncleared.
	if f := giodeUnderlay; f != nil {
		target, err := w.ctx.RenderTarget()
		if err != nil {
			return err
		}
		t := giodeTarget(target, viewport)
		t.giodeDescribe(giodeSurface)
		f(t)`,
	},
	{
		file: "app/window.go",
		old: `			// screenshots.
			f(giodeTarget(target, viewport))`,
		new: `			// screenshots.
			f(t)`,
	},

	// The OpenGL renderer: the last step of its frames.
	{
		file: "gpu/internal/opengl/opengl.go",
		old: `	giodeCaps [4]bool
`,
		new: `	giodeCaps [4]bool
	giodeOut  giodeOutput
`,
	},
	{
		file: "gpu/internal/opengl/opengl.go",
		old:  `		if !fbSRGB && viewport != (image.Point{}) {`,
		new:  `		if (!fbSRGB || b.giodeOut.linear) && viewport != (image.Point{}) {`,
	},
	{
		file: "gpu/internal/opengl/opengl.go",
		old: `		b.sRGBFBO.Blit()
`,
		new: `		if b.giodeOut.linear {
			b.giodeBlitLinear()
		} else {
			b.sRGBFBO.Blit()
		}
`,
	},
	{
		file: "gpu/internal/opengl/srgb.go",
		old: `	format   textureTriple
}`,
		new: `	format   textureTriple
	giode    giodeBlit
}`,
	},
	{
		file: "gpu/internal/opengl/srgb.go",
		old: `func (s *SRGBFBO) Release() {
`,
		new: `func (s *SRGBFBO) Release() {
	s.giode.release(s.c, s.state)
`,
	},

	// EGL.
	{
		file: "internal/egl/egl.go",
		old: `	surfaceless bool
}`,
		new: `	surfaceless bool
	giodeHDR    bool
}`,
	},

	// Windows.
	{
		file: "app/egl_windows.go",
		old: `		initializer: func(w *window) (context, error) {
`,
		new: `		initializer: func(w *window) (context, error) {
			if w.w.giodeWantHDR() {
				if ctx, err := giodeNewHDRContext(w); err == nil {
					return ctx, nil
				}
			}
`,
	},
	{
		file: "app/os_windows.go",
		old: `type window struct {
	hwnd syscall.Handle
`,
		new: `type window struct {
	giodeMonitor giodeMonitorInfo

	hwnd syscall.Handle
`,
	},
	{
		file: "app/os_windows.go",
		old: `	case windows.WM_PAINT:
		w.draw(true)`,
		new: `	case giodeWMDisplayChange:
		// giode: HDR was switched, or the displays changed.
		w.giodeMonitor.changed()
		w.w.w.Invalidate()
	case windows.WM_PAINT:
		w.draw(true)`,
	},
	{
		file: "app/os_windows.go",
		old: `	case windows.WM_WINDOWPOSCHANGED:
		w.update()
`,
		new: `	case windows.WM_WINDOWPOSCHANGED:
		w.update()
		w.giodeMonitor.moved(w)
`,
	},

	// Wayland.
	{
		file: "app/egl_wayland.go",
		old: `	newWaylandEGLContext = func(w *window) (context, error) {
`,
		new: `	newWaylandEGLContext = func(w *window) (context, error) {
		if w.w.giodeWantHDR() {
			if ctx, err := giodeNewHDRContext(w); err == nil {
				return ctx, nil
			}
		}
		w.giodeColorReset()
`,
	},
	{
		file: "app/os_wayland.go",
		old: `#include "wayland_xdg_activation.h"
`,
		new: `#include "wayland_xdg_activation.h"
#include "wayland_color_management.h"
`,
	},
	{
		file: "app/os_wayland.go",
		old: `type wlDisplay struct {
`,
		new: `type wlDisplay struct {
	giodeColor giodeColorManager

`,
	},
	{
		file: "app/os_wayland.go",
		old: `type window struct {
	w          *callbacks
`,
		new: `type window struct {
	giodeColor giodeColorSurface

	w          *callbacks
`,
	},
	{
		file: "app/os_wayland.go",
		old:  `	case "xdg_activation_v1":`,
		new: `	case "wp_color_manager_v1":
		d.giodeColorBind(reg, name)
	case "xdg_activation_v1":`,
	},
	{
		file: "app/os_wayland.go",
		old: `func (w *window) destroy() {
`,
		new: `func (w *window) destroy() {
	w.giodeColorDestroy()
`,
	},

	// macOS.
	{
		file: "app/gl_macos.go",
		old: `	view C.CFTypeRef

	glFlush C.PFN_glFlush
}`,
		new: `	view C.CFTypeRef

	glFlush    C.PFN_glFlush
	giodeIsHDR bool
}`,
	},
	{
		file: "app/gl_macos.go",
		old:  `	ctx := C.gio_createGLContext()`,
		new:  `	ctx, giodeIsHDR := giodeCreateContext(w, func() C.CFTypeRef { return C.gio_createGLContext() })`,
	},
	{
		file: "app/gl_macos.go",
		old: `		glFlush: glFlush,
	}`,
		new: `		glFlush: glFlush,

		giodeIsHDR: giodeIsHDR,
	}`,
	},
	{
		file: "app/gl_macos.go",
		old: `	if c.ctx != 0 {
		C.gio_clearCurrentContext()
		C.CFRelease(c.ctx)`,
		new: `	if c.ctx != 0 {
		C.gio_clearCurrentContext()
		c.giodeReleaseHDR()
		C.CFRelease(c.ctx)`,
	},
}
