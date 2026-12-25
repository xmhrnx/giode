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
//   - Windows: a 16 bit float surface, scRGB, through DirectComposition,
//     with Direct3D 11 or ANGLE.
//   - macOS and iOS: a floating point CAMetalLayer with EDR and extended
//     linear sRGB; on macOS in builds with the nometal tag, a 64 bit float
//     NSOpenGLContext in such a window.
//   - Android 15 on: a 16 bit float EGL surface, scRGB, in a SurfaceView
//     that asks for HDR headroom.
//   - Wayland: a 16 bit float EGL surface, described with the
//     color-management protocol.
//
// Gio's OpenGL renderer draws its UI in linear light to an sRGB texture and
// gamma-encodes it into a surface that doesn't do so itself. For these
// surfaces that last step passes on linear values scaled to SDR white. The
// Direct3D and Metal ones draw to the surface, which encodes: a linear one
// takes the same values, scaled in blending for Direct3D's scRGB. Everything else goes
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
	{file: "app/giode_screen_macos.m", new: hdrFile("hdr/screen_macos.m.txt")},
	{file: "app/giode_screen_ios.m", new: hdrFile("hdr/screen_ios.m.txt")},
	{file: "app/giode_hdr_metal_darwin.go", new: hdrFile("hdr/metal_darwin.go.txt")},
	{file: "app/giode_hdr_metal_darwin.m", new: hdrFile("hdr/metal_darwin.m.txt")},
	{file: "app/giode_hdr_d3d11_windows.go", new: hdrFile("hdr/d3d11_windows.go.txt")},
	{file: "gpu/internal/d3d11/giode_hdr_windows.go", new: hdrFile("hdr/d3d11_output_windows.go.txt")},
	{file: "app/giode_hdr_android.go", new: hdrFile("hdr/egl_android.go.txt")},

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
				if w.giodeHDRFallback(err) {
					continue
				}
				w.destroyGPU()`,
	},
	{
		file: "app/window.go",
		old: `			if err := w.ctx.Lock(); err != nil {
				w.destroyGPU()`,
		new: `			if err := w.ctx.Lock(); err != nil {
				if w.giodeHDRFallback(err) {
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
				if w.giodeHDRFallback(err) {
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
				if w.giodeHDRFallback(err) {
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
		if err != nil && w.giodeHDRPresentFailed(err) {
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

	// Direct3D 11.
	{
		file: "app/d3d11_windows.go",
		old: `	width, height int
}`,
		new: `	width, height int

	giodeIsHDR bool
	giodeComp  giodeComposition
}`,
	},
	{
		file: "app/d3d11_windows.go",
		old: `			swchain, err := d3d11.CreateSwapChain(dev, hwnd)
`,
		new: `			if w.w.giodeWantHDR() {
				if swchain, comp, err := giodeHDRSwapChain(w, dev, hwnd); err == nil {
					return &d3d11Context{win: w, dev: dev, ctx: ctx, swchain: swchain, giodeIsHDR: true, giodeComp: comp}, nil
				}
			}
			swchain, err := d3d11.CreateSwapChain(dev, hwnd)
`,
	},
	{
		file: "app/d3d11_windows.go",
		old:  `	if err := c.swchain.ResizeBuffers(0, 0, 0, d3d11.DXGI_FORMAT_UNKNOWN, 0); err != nil {`,
		new: `	if c.giodeIsHDR {
		if err := c.giodeResize(width, height); err != nil {
			return err
		}
	} else if err := c.swchain.ResizeBuffers(0, 0, 0, d3d11.DXGI_FORMAT_UNKNOWN, 0); err != nil {`,
	},
	{
		file: "app/d3d11_windows.go",
		old: `func (c *d3d11Context) Release() {
	c.releaseFBO()
`,
		new: `func (c *d3d11Context) Release() {
	c.releaseFBO()
	c.giodeComp.release()
`,
	},
	{
		file: "gpu/internal/d3d11/d3d11_windows.go",
		old: `	floatFormat uint32
}`,
		new: `	floatFormat uint32

	giodeOut giodeOutput
}`,
	},
	{
		file: "gpu/internal/d3d11/d3d11_windows.go",
		old: `	topology driver.Topology
}`,
		new: `	topology driver.Topology

	giodeOutput bool // draws to the window
}`,
	},
	{
		file: "gpu/internal/d3d11/d3d11_windows.go",
		old: `		topology: desc.Topology,
	}, nil`,
		new: `		topology: desc.Topology,

		giodeOutput: desc.PixelFormat == driver.TextureFormatOutput,
	}, nil`,
	},
	{
		file: "gpu/internal/d3d11/d3d11_windows.go",
		old:  `	b.ctx.OMSetBlendState(p.blend, nil, 0xffffffff)`,
		new: `	if !b.giodeBlend(p) {
		b.ctx.OMSetBlendState(p.blend, nil, 0xffffffff)
	}`,
	},
	{
		file: "gpu/internal/d3d11/d3d11_windows.go",
		old: `		b.clearColor = [4]float32{c.R, c.G, c.B, c.A}
`,
		new: `		b.clearColor = [4]float32{c.R, c.G, c.B, c.A}
		b.giodeClearColor(t)
`,
	},
	{
		file: "gpu/internal/d3d11/d3d11_windows.go",
		old: `func (b *Backend) Release() {
`,
		new: `func (b *Backend) Release() {
	b.giodeOut.release()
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

	// Metal.
	{
		file: "app/metal_darwin.go",
		old: `	texture  C.CFTypeRef
}`,
		new: `	texture  C.CFTypeRef

	giodeIsHDR bool
}`,
	},
	{
		file: "app/metal_darwin.go",
		old: `	C.setupLayer(layer, dev)
`,
		new: `	C.setupLayer(layer, dev)
	giodeIsHDR := giodeSetupHDR(w, layer)
`,
	},
	{
		file: "app/metal_darwin.go",
		old: `		queue: queue,
	}
	return c, nil`,
		new: `		queue: queue,

		giodeIsHDR: giodeIsHDR,
	}
	return c, nil`,
	},
	{
		file: "app/metal_darwin.go",
		old: `func (c *mtlContext) API() gpu.API {
`,
		new: `func (c *mtlContext) API() gpu.API {
	if c.giodeIsHDR {
		return gpu.Metal{
			Device:      uintptr(c.dev),
			Queue:       uintptr(c.queue),
			PixelFormat: int(C.MTLPixelFormatRGBA16Float),
		}
	}
`,
	},
	{
		file: "app/metal_darwin.go",
		old: `func (c *mtlContext) Release() {
`,
		new: `func (c *mtlContext) Release() {
	c.giodeReleaseHDR()
`,
	},

	// Android.
	{
		file: "app/egl_android.go",
		old: `	newAndroidGLESContext = func(w *window) (context, error) {
`,
		new: `	newAndroidGLESContext = func(w *window) (context, error) {
		if w.callbacks.giodeWantHDR() {
			if ctx, err := giodeNewHDRContext(w); err == nil {
				return ctx, nil
			}
		}
`,
	},
	{
		file: "app/egl_android.go",
		old:  `		if err := c.Context.CreateSurface(c.eglSurf); err != nil {`,
		new:  `		if err := c.giodeCreateSurface(c.eglSurf); err != nil {`,
	},
	{
		file: "app/egl_android.go",
		old: `	if c.Context != nil {
		c.Context.Release()`,
		new: `	if c.Context != nil {
		if c.giodeHDR() {
			c.win.giodeRequestHDR(false)
		}
		c.Context.Release()`,
	},
	{
		file: "app/os_android.go",
		old: `	updateCaret        C.jmethodID
}`,
		new: `	updateCaret        C.jmethodID
	giodeHeadroom      C.jmethodID
	giodeRequestHDR    C.jmethodID
}`,
	},
	{
		file: "app/os_android.go",
		old: `		m.updateCaret = getMethodID(env, class, "updateCaret", "(FFFFFFFFFF)V")
`,
		new: `		m.updateCaret = getMethodID(env, class, "updateCaret", "(FFFFFFFFFF)V")
		m.giodeHeadroom = getMethodID(env, class, "giodeHeadroom", "()F")
		m.giodeRequestHDR = getMethodID(env, class, "giodeRequestHDR", "(Z)V")
`,
	},
	{
		file: "app/os_android.go",
		old: `//export Java_org_gioui_GioView_giodeReturnDone
`,
		new: `// giodeHeadroom is how many times brighter than SDR white the view's
// display goes, 1 for one without HDR.
func (w *window) giodeHeadroom() (headroom float32) {
	runInJVM(javaVM(), func(env *C.JNIEnv) {
		headroom = float32(C.jni_CallFloatMethod(env, w.view, gioView.giodeHeadroom))
	})
	return headroom
}

// giodeRequestHDR asks for the display's HDR brightness for the view's
// surface, or no longer.
func (w *window) giodeRequestHDR(on bool) {
	arg := jvalue(C.JNI_FALSE)
	if on {
		arg = C.JNI_TRUE
	}
	runInJVM(javaVM(), func(env *C.JNIEnv) {
		callVoidMethod(env, w.view, gioView.giodeRequestHDR, arg)
	})
}

//export Java_org_gioui_GioView_giodeHDRChanged
func Java_org_gioui_GioView_giodeHDRChanged(env *C.JNIEnv, class C.jclass, view C.jlong) {
	if w, ok := cgo.Handle(view).Value().(*window); ok {
		w.callbacks.Invalidate()
	}
}

//export Java_org_gioui_GioView_giodeReturnDone
`,
	},
	{
		file: "app/GioView.java",
		old: `	static private native boolean giodeReturnDone();
`,
		new: `	static private native boolean giodeReturnDone();
	static private native void giodeHDRChanged(long handle);
`,
	},
	{
		file: "app/GioView.java",
		old: `	protected void unregister() {
`,
		new: `	// giode: HDR surfaces, from Android 15 on, whose methods are called by
	// name for apps built with an older SDK.
	private static final int GIODE_HDR_SDK = 35;
	private Display giodeHDRDisplay;
	private Object giodeHDRListener;
	private float giodeHighestHeadroom = 1;
	private boolean giodeHDROn;

	// giodeHeadroom is how many times brighter than SDR white the display
	// goes, 1 for one without HDR. Until something asks for it Android
	// leaves the present headroom at 1; it's what it could be then.
	float giodeHeadroom() {
		if (Build.VERSION.SDK_INT < GIODE_HDR_SDK) {
			return 1;
		}
		Display d = getDisplay();
		if (d == null) {
			return 1;
		}
		try {
			if (d != giodeHDRDisplay) {
				giodeWatchHDR(d);
			}
			if (giodeHighestHeadroom <= 1) {
				return 1;
			}
			float now = (Float)Display.class.getMethod("getHdrSdrRatio").invoke(d);
			return now > 1 ? now : giodeHighestHeadroom;
		} catch (ReflectiveOperationException | RuntimeException e) {
			return 1;
		}
	}

	// giodeWatchHDR reads what a display could do, and draws a frame when
	// its headroom changes.
	private void giodeWatchHDR(Display d) throws ReflectiveOperationException {
		giodeUnwatchHDR();
		giodeHDRDisplay = d;
		giodeHighestHeadroom = 1;
		if (!(Boolean)Display.class.getMethod("isHdrSdrRatioAvailable").invoke(d)) {
			return;
		}
		if (Build.VERSION.SDK_INT >= 36) {
			giodeHighestHeadroom = (Float)Display.class.getMethod("getHighestHdrSdrRatio").invoke(d);
		} else if (d.getHdrCapabilities() != null) {
			// Relative to BT.2408's SDR white.
			giodeHighestHeadroom = d.getHdrCapabilities().getDesiredMaxLuminance() / 203;
		}
		if (giodeHDROn) {
			giodeRequestHDR(true);
		}
		java.util.concurrent.Executor ui = new java.util.concurrent.Executor() {
			@Override public void execute(Runnable r) { post(r); }
		};
		java.util.function.Consumer<Display> listener = new java.util.function.Consumer<Display>() {
			@Override public void accept(Display d) {
				if (nhandle != 0) {
					giodeHDRChanged(nhandle);
				}
			}
		};
		Display.class.getMethod("registerHdrSdrRatioChangedListener", java.util.concurrent.Executor.class, java.util.function.Consumer.class).invoke(d, ui, listener);
		giodeHDRListener = listener;
	}

	private void giodeUnwatchHDR() {
		if (giodeHDRListener != null) {
			try {
				Display.class.getMethod("unregisterHdrSdrRatioChangedListener", java.util.function.Consumer.class).invoke(giodeHDRDisplay, giodeHDRListener);
			} catch (ReflectiveOperationException | RuntimeException e) {
				// The display is gone.
			}
		}
		giodeHDRListener = null;
		giodeHDRDisplay = null;
	}

	// giodeRequestHDR asks for the display's highest brightness for the
	// surface, or no longer. Its extended range values have 1.0 at SDR white.
	void giodeRequestHDR(boolean on) {
		giodeHDROn = on;
		if (Build.VERSION.SDK_INT < GIODE_HDR_SDK) {
			return;
		}
		// Not in the middle of drawing a frame: it updates the surface.
		post(new Runnable() {
			@Override public void run() {
				float headroom = giodeHDROn ? Math.max(1, Math.min(giodeHighestHeadroom, 10000)) : 0;
				try {
					SurfaceView.class.getMethod("setDesiredHdrHeadroom", float.class).invoke(GioView.this, headroom);
				} catch (ReflectiveOperationException | RuntimeException e) {
					// The system chooses.
				}
			}
		});
	}

	protected void unregister() {
		giodeUnwatchHDR();
`,
	},
}
