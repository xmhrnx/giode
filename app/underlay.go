package app

import (
	"errors"
	"image"
	"unsafe"

	"github.com/xmhrnx/giode/v2/internal/platform/giopatch"
	"github.com/xmhrnx/giode/v2/internal/platform/gl"
)

// GPUAPI is the graphics API of a window's GPU context.
type GPUAPI int

const (
	GPUOpenGL GPUAPI = iota + 1
	GPUMetal
	GPUDirect3D11
	GPUVulkan
)

// GPUColorSpace is what the values in a window's surface mean.
type GPUColorSpace int

const (
	// GPUColorSRGB is the usual surface: sRGB in 8 bits a channel.
	GPUColorSRGB GPUColorSpace = iota
	// GPUColorLinear is an HDR surface of 16 bit floats in extended linear
	// sRGB: BT.709 primaries, no gamma, 1.0 at SDR white, brighter above
	// it and outside BT.709 below 0. macOS, iOS, Android and most Wayland
	// compositors.
	GPUColorLinear
	// GPUColorSCRGB is GPUColorLinear with 1.0 at 80 cd/m² rather than at
	// SDR white. Windows.
	GPUColorSCRGB
)

// GPUTarget is the frame Config.Underlay draws into: the window's
// render target, with its GPU context current.
type GPUTarget struct {
	API GPUAPI
	// Framebuffer is the OpenGL (ES) framebuffer object to draw into; 0
	// is the window's default framebuffer.
	Framebuffer uint32
	// Texture is the Metal MTLTexture (id<MTLTexture>) or the Direct3D
	// 11 ID3D11RenderTargetView to draw into, or the Vulkan VkImage.
	Texture uintptr
	// Size is the target's size in pixels.
	Size image.Point
	// HDR reports a surface that shows more than SDR white; see
	// App.SetHDR.
	HDR bool
	// ColorSpace is what the surface's values mean.
	ColorSpace GPUColorSpace
	// SDRWhite and PeakBrightness are the brightness, in cd/m², of SDR
	// white and of the brightest white on the window's display: where the
	// peak isn't above SDR white, the display shows no HDR now. They change
	// when the window moves to another display and when HDR or the
	// brightness is changed in the system settings, for which a frame is
	// drawn; fit the picture to them each frame. macOS, iOS and Android
	// tell only how the two relate: there SDR white counts as 203. They're
	// 0 when unknown, as on X11 or without an up to date giode CLI.
	SDRWhite, PeakBrightness float32
	// GetProcAddress looks up an OpenGL (ES) function of the window's
	// context by name - what engines ask for to load GL themselves
	// (libmpv's get_proc_address): through ANGLE's libEGL.dll on
	// Windows, EGL on Linux and Android, the OpenGL framework on macOS
	// and OpenGLES on iOS. It returns nil for a name it doesn't know.
	// It's nil for other APIs.
	GetProcAddress func(name string) unsafe.Pointer
}

// SDRWhiteValue is what SDR white is in an HDR surface: multiply an
// engine's linear output, in which 1.0 is SDR white, by it. It's 1 for
// other color spaces than GPUColorSCRGB.
func (t GPUTarget) SDRWhiteValue() float32 {
	if t.ColorSpace == GPUColorSCRGB && t.SDRWhite > 0 {
		return t.SDRWhite / 80
	}
	return 1
}

// gpuTarget makes the GPUTarget of a frame.
func gpuTarget(api int, fb uint32, handle uintptr, w, h int, s giopatch.Surface) GPUTarget {
	t := GPUTarget{
		API: GPUAPI(api), Framebuffer: fb, Texture: handle, Size: image.Pt(w, h),
		HDR: s.HDR, ColorSpace: GPUColorSpace(s.ColorSpace), SDRWhite: s.SDRWhite, PeakBrightness: s.PeakBrightness,
	}
	if t.API == GPUOpenGL {
		t.GetProcAddress = gl.GetProcAddress
	}
	return t
}

// Renderer selects the GPU API of the app's window.
type Renderer int

const (
	// RendererDefault is Gio's choice: Metal on macOS and iOS, Direct3D
	// 11 on Windows, OpenGL ES elsewhere.
	RendererDefault Renderer = iota
	// RendererOpenGL asks for OpenGL (ES) on every platform, for
	// engines that render with OpenGL (libmpv, most video, 3D and map
	// engines): on Windows through ANGLE (libEGL.dll and libGLESv2.dll
	// next to the executable), on macOS and iOS through the nometal
	// build tag (renderer = "opengl" in giode.toml).
	RendererOpenGL
)

// setupRenderer installs the underlay and renderer choice before the
// window is created.
func setupRenderer(cfg Config) error {
	if cfg.Underlay == nil && cfg.Renderer == RendererDefault {
		return nil
	}
	if cfg.Renderer == RendererOpenGL && gl.MetalOnly {
		return errors.New("giode: Config.Renderer OpenGL on macOS and iOS needs the nometal build tag: set renderer = \"opengl\" in giode.toml")
	}
	return installUnderlay(cfg.Underlay, cfg.UnderlayRelease, cfg.Renderer == RendererOpenGL)
}

// underlayFrameDone runs on the render thread after the UI is drawn
// over the underlay: the MCP screenshot reads the frame back here,
// since an offscreen render of the UI alone lacks the underlay.
func underlayFrameDone(t GPUTarget) {
	if a := currentApp.Load(); a != nil && a.mcp != nil {
		a.mcp.CaptureUnderlay(t.API == GPUOpenGL, func() *image.RGBA { return readFramebuffer(t) })
	}
}

// Invalidate asks for a new frame. It's safe to call from any
// goroutine: an underlay's new video frame is ready, say.
func (a *App) Invalidate() {
	a.invalidate()
}

// installUnderlay hands the underlay and its hooks to giode's patched
// Gio.
func installUnderlay(f func(GPUTarget), release func(), forceGL bool) error {
	var draw, after func(giopatch.Target)
	if f != nil {
		draw = func(t giopatch.Target) {
			f(gpuTarget(t.API, t.Framebuffer, t.Handle, t.Width, t.Height, giopatch.SurfaceOf(t)))
		}
		after = func(t giopatch.Target) {
			underlayFrameDone(gpuTarget(t.API, t.Framebuffer, t.Handle, t.Width, t.Height, giopatch.SurfaceOf(t)))
		}
	}
	return giopatch.SetUnderlay(draw, after, release, forceGL)
}
