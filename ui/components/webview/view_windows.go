//go:build windows && (amd64 || arm64)

package webview

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/combridge"
	wv "github.com/wailsapp/go-webview2/pkg/webview2"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

// WebView2 calls its completion handlers on the owning STA. Keep creation
// asynchronous so the Gio window thread continues to pump messages.
type edgeView struct {
	host       platform.Host
	emit       func(event)
	parent     uintptr
	controller *wv.ICoreWebView2Controller
	browser    *wv.ICoreWebView2
	closed     bool
	rect       image.Rectangle
	pending    *document
}

type controllerReady interface {
	ready(uintptr, *wv.ICoreWebView2Controller)
}
type navigationStart interface {
	start(*wv.ICoreWebView2NavigationStartingEventArgs)
}
type navigationEnd interface {
	end(*wv.ICoreWebView2NavigationCompletedEventArgs)
}

type scriptReply func(string, error)

func init() {
	combridge.RegisterVTable[combridge.IUnknown, scriptReply]("{49511172-CC67-4BCA-9923-137112F4C4CC}",
		func(this, hr uintptr, result *uint16) uintptr {
			done := combridge.Resolve[scriptReply](this)
			if int32(hr) < 0 {
				done("", fmt.Errorf("webview: ExecuteScript failed (%#x)", uint32(hr)))
				return 0
			}
			var value *string
			if err := json.Unmarshal([]byte(windows.UTF16PtrToString(result)), &value); err != nil || value == nil {
				done("", errors.New("webview: JavaScript must return a string"))
			} else {
				done(*value, nil)
			}
			return 0
		})
	combridge.RegisterVTable[combridge.IUnknown, controllerReady]("{6C4819F3-C9B7-4260-8127-C9F5BDE7F68C}",
		func(this, hr uintptr, c *wv.ICoreWebView2Controller) uintptr {
			combridge.Resolve[controllerReady](this).ready(hr, c)
			return 0
		})
	combridge.RegisterVTable[combridge.IUnknown, navigationStart]("{9ADBE429-F36D-432B-9DDC-F8881FBD76E3}",
		func(this, _ uintptr, args *wv.ICoreWebView2NavigationStartingEventArgs) uintptr {
			combridge.Resolve[navigationStart](this).start(args)
			return 0
		})
	combridge.RegisterVTable[combridge.IUnknown, navigationEnd]("{D33A35BF-1C49-4F98-93AB-006E0533FE1C}",
		func(this, _ uintptr, args *wv.ICoreWebView2NavigationCompletedEventArgs) uintptr {
			combridge.Resolve[navigationEnd](this).end(args)
			return 0
		})
}

func newDriver(h platform.Host, emit func(event)) (driver, error) {
	v := &edgeView{host: h, emit: emit, parent: h.NativeHandle()}
	if v.parent == 0 {
		return nil, platform.ErrNotSupported
	}
	data, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	folder := filepath.Join(data, filepath.Base(exe), "WebView2")
	h.RunOnWindow(func() {
		err = windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED)
		if err != nil && err != syscall.Errno(1) {
			return
		} // S_FALSE also needs CoUninitialize.
		err = webviewloader.CreateCoreWebView2EnvironmentWithOptions(v, webviewloader.WithUserDataFolder(folder))
		if err != nil {
			windows.CoUninitialize()
		}
	})
	if err != nil {
		return nil, fmt.Errorf("webview: start WebView2 runtime: %w", err)
	}
	return v, nil
}

func (v *edgeView) EnvironmentCompleted(code webviewloader.HRESULT, env *webviewloader.ICoreWebView2Environment) webviewloader.HRESULT {
	if v.closed {
		return 0
	}
	if code < 0 || env == nil {
		v.emit(event{err: fmt.Errorf("webview: WebView2 environment failed (%#x)", uint32(code))})
		return 0
	}
	ready := combridge.New[controllerReady](v)
	defer ready.Close()
	// HWND and BOOL are passed by value. Generated wrappers for these
	// setters in go-webview2 v1.0.23 pass their addresses instead.
	e := (*wv.ICoreWebView2Environment)(unsafe.Pointer(env))
	hr, _, _ := e.Vtbl.CreateCoreWebView2Controller.Call(uintptr(unsafe.Pointer(e)), v.parent, ready.Ref())
	v.check(hr)
	return 0
}

func (v *edgeView) check(hr uintptr) bool {
	if int32(hr) < 0 {
		v.emit(event{err: fmt.Errorf("webview: WebView2 failed (%#x)", uint32(hr))})
		return false
	}
	return true
}

func (v *edgeView) ready(hr uintptr, c *wv.ICoreWebView2Controller) {
	if v.closed {
		if c != nil {
			c.Close()
		}
		return
	}
	if !v.check(hr) || c == nil {
		return
	}
	c.AddRef()
	v.controller = c
	browser, err := c.GetCoreWebView2()
	if err != nil {
		v.emit(event{err: err})
		return
	}
	v.browser = browser
	start := combridge.New[navigationStart](v)
	defer start.Close()
	end := combridge.New[navigationEnd](v)
	defer end.Close()
	var token wv.EventRegistrationToken
	for _, reg := range []struct {
		proc wv.ComProc
		ref  uintptr
	}{
		{browser.Vtbl.AddNavigationStarting, start.Ref()},
		{browser.Vtbl.AddNavigationCompleted, end.Ref()},
	} {
		result, _, _ := reg.proc.Call(uintptr(unsafe.Pointer(browser)), reg.ref, uintptr(unsafe.Pointer(&token)))
		v.check(result)
	}
	v.resize()
	if d := v.pending; d != nil {
		v.pending = nil
		op := navigate
		if d.html {
			op = loadHTML
		}
		if err := v.execute(op, d.value); err != nil {
			v.emit(event{err: err})
		}
	}
}

// WebView2 string getters write an allocated LPWSTR through an output pointer.
func (v *edgeView) address(get wv.ComProc, obj unsafe.Pointer, loaded bool) {
	var ptr *uint16
	hr, _, _ := get.Call(uintptr(obj), uintptr(unsafe.Pointer(&ptr)))
	if !v.check(hr) {
		return
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(ptr))
	v.emit(event{url: windows.UTF16PtrToString(ptr), loaded: loaded})
}

func (v *edgeView) start(args *wv.ICoreWebView2NavigationStartingEventArgs) {
	if !v.closed {
		v.address(args.Vtbl.GetUri, unsafe.Pointer(args), false)
	}
}

func (v *edgeView) end(args *wv.ICoreWebView2NavigationCompletedEventArgs) {
	if v.closed {
		return
	}
	if ok, err := args.GetIsSuccess(); err != nil {
		v.emit(event{err: err})
	} else if !ok {
		code, _ := args.GetWebErrorStatus()
		v.emit(event{err: fmt.Errorf("webview: navigation failed (WebView2 status %d)", code)})
	} else {
		v.address(v.browser.Vtbl.GetSource, unsafe.Pointer(v.browser), true)
	}
}

func (v *edgeView) place(r image.Rectangle, _ float32) {
	v.host.RunOnWindow(func() { v.rect = r; v.resize() })
}

func (v *edgeView) resize() {
	c, r := v.controller, v.rect
	if c == nil {
		return
	}
	var show uintptr
	if !r.Empty() {
		show = 1
		bounds := wv.RECT{Left: int32(r.Min.X), Top: int32(r.Min.Y), Right: int32(r.Max.X), Bottom: int32(r.Max.Y)}
		if err := c.PutBounds(bounds); err != nil {
			v.emit(event{err: err})
		}
	}
	hr, _, _ := c.Vtbl.PutIsVisible.Call(uintptr(unsafe.Pointer(c)), show)
	v.check(hr)
}

func (v *edgeView) command(op action, value string) error {
	var err error
	v.host.RunOnWindow(func() { err = v.execute(op, value) })
	return err
}

func (v *edgeView) execute(op action, value string) error {
	if v.browser == nil {
		if op != navigate && op != loadHTML {
			return ErrDetached
		}
		v.pending = &document{html: op == loadHTML, value: value}
		return nil
	}
	switch op {
	case navigate:
		return v.browser.Navigate(value)
	case loadHTML:
		return v.browser.NavigateToString(value)
	case back:
		return v.browser.GoBack()
	case forward:
		return v.browser.GoForward()
	case reload:
		return v.browser.Reload()
	default:
		return v.browser.Stop()
	}
}

func (v *edgeView) close() {
	v.host.RunOnWindow(func() {
		v.closed = true
		if c := v.controller; c != nil {
			c.Close()
			if b := v.browser; b != nil {
				b.Vtbl.CallRelease(unsafe.Pointer(b))
			}
			c.Vtbl.CallRelease(unsafe.Pointer(c))
		}
		windows.CoUninitialize()
	})
}

func (v *edgeView) evaluate(script string, done func(string, error)) error {
	var err error
	v.host.RunOnWindow(func() {
		if v.closed || v.browser == nil {
			err = ErrDetached
			return
		}
		source, conversionErr := windows.UTF16PtrFromString(script)
		if conversionErr != nil {
			err = conversionErr
			return
		}
		reply := combridge.New[scriptReply](done)
		defer reply.Close()
		hr, _, _ := v.browser.Vtbl.ExecuteScript.Call(uintptr(unsafe.Pointer(v.browser)), uintptr(unsafe.Pointer(source)), reply.Ref())
		if int32(hr) < 0 {
			err = fmt.Errorf("webview: submit ExecuteScript (%#x)", uint32(hr))
		}
	})
	return err
}
