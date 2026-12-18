package native

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/xmhrnx/giode/v2/internal/platform"
	"golang.org/x/sys/windows"
)

var (
	user           = windows.NewLazySystemDLL("user32.dll")
	common         = windows.NewLazySystemDLL("comctl32.dll")
	gdi            = windows.NewLazySystemDLL("gdi32.dll")
	theme          = windows.NewLazySystemDLL("uxtheme.dll").NewProc("SetWindowTheme")
	createWindow   = user.NewProc("CreateWindowExW")
	destroyWindow  = user.NewProc("DestroyWindow")
	moveWindow     = user.NewProc("MoveWindow")
	send           = user.NewProc("SendMessageW")
	show           = user.NewProc("ShowWindow")
	enable         = user.NewProc("EnableWindow")
	setFocus       = user.NewProc("SetFocus")
	setText        = user.NewProc("SetWindowTextW")
	getText        = user.NewProc("GetWindowTextW")
	textLength     = user.NewProc("GetWindowTextLengthW")
	initControls   = common.NewProc("InitCommonControlsEx")
	subclass       = common.NewProc("SetWindowSubclass")
	removeSubclass = common.NewProc("RemoveWindowSubclass")
	defSubclass    = common.NewProc("DefSubclassProc")
	createFont     = gdi.NewProc("CreateFontW")
	deleteObject   = gdi.NewProc("DeleteObject")
	controls       sync.Map
	wndProc        = syscall.NewCallback(controlProc)
)

type winControl struct {
	h                      platform.Host
	id                     uint64
	kind                   string
	container, child, font uintptr
	updating               bool
	size                   float32
	scale                  float32
}

func wide(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}

func createChild(parent uintptr, class string, style uintptr) (uintptr, error) {
	name := wide(class)
	hwnd, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(name)), 0, style|0x40000000, 0, 0, 1, 1, parent, 0, 0, 0)
	runtime.KeepAlive(name)
	if hwnd == 0 {
		return 0, err
	}
	return hwnd, nil
}

func openDriver(h platform.Host, kind string, id uint64) (driver, error) {
	parent := h.NativeHandle()
	if parent == 0 {
		return nil, platform.ErrNotSupported
	}
	var class string
	var style uintptr
	switch kind {
	case "button", "floating":
		class = "BUTTON"
	case "checkbox", "switch":
		class, style = "BUTTON", 3 // BS_AUTOCHECKBOX
	case "text", "password", "search", "textarea":
		class, style = "EDIT", 0x00800080
		if kind == "password" {
			style |= 0x20
		}
		if kind == "textarea" {
			style = 0x00a01044
		}
	case "select":
		class, style = "COMBOBOX", 0x00200003
	case "slider":
		class, style = "msctls_trackbar32", 0x10
	case "progress":
		class, style = "msctls_progress32", 1
	case "date", "time":
		class = "SysDateTimePick32"
		if kind == "time" {
			style = 9
		}
	case "calendar":
		class = "SysMonthCal32"
	default:
		return nil, platform.ErrNotSupported
	}
	d := &winControl{h: h, kind: kind, id: id, scale: 1}
	var err error
	h.RunOnWindow(func() {
		args := [2]uint32{8, 0x1ff}
		initControls.Call(uintptr(unsafe.Pointer(&args)))
		// The container clips the full control without resizing its contents.
		d.container, err = createChild(parent, "STATIC", 0x06000000)
		if err != nil {
			return
		}
		d.child, err = createChild(d.container, class, style|0x10010000)
		if err != nil {
			destroyWindow.Call(d.container)
			return
		}
		controls.Store(d.container, d)
		if ok, _, e := subclass.Call(d.container, wndProc, 1, 0); ok == 0 {
			controls.Delete(d.container)
			destroyWindow.Call(d.container)
			err = fmt.Errorf("native: subclass: %w", e)
			return
		}
		if kind == "slider" || kind == "progress" {
			send.Call(d.child, 0x406, 0, 1000)
		}
	})
	if err != nil {
		return nil, err
	}
	return d, nil
}

// Child notifications are delivered synchronously to the container on
// its owning thread. Programmatic changes must not echo back as user edits.
func controlProc(hwnd, msg, wp, lp, sub, ref uintptr) uintptr {
	if v, ok := controls.Load(hwnd); ok {
		d := v.(*winControl)
		if !d.updating {
			switch msg {
			case 0x111: // WM_COMMAND
				code := wp >> 16
				switch d.kind {
				case "button", "floating":
					if code == 0 {
						notify(d.id, "")
					}
				case "checkbox", "switch":
					if code == 0 {
						v, _, _ := send.Call(d.child, 0xf0, 0, 0)
						notify(d.id, strconv.FormatBool(v == 1))
					}
				case "text", "textarea", "password", "search":
					if code == 0x300 {
						notify(d.id, d.text())
					}
				case "select":
					if code == 1 {
						v, _, _ := send.Call(d.child, 0x147, 0, 0)
						notify(d.id, strconv.Itoa(int(v)))
					}
				}
			case 0x114: // WM_HSCROLL
				if d.kind == "slider" {
					v, _, _ := send.Call(d.child, 0x400, 0, 0)
					notify(d.id, strconv.FormatFloat(float64(v)/1000, 'f', -1, 64))
				}
			case 0x4e: // WM_NOTIFY
				if lp != 0 {
					header := (*struct {
						from, id uintptr
						code     int32
					})(*(*unsafe.Pointer)(unsafe.Pointer(&lp)))
					if header.from == d.child && ((d.kind == "calendar" && header.code == -749) || ((d.kind == "date" || d.kind == "time") && header.code == -759)) {
						var t windows.Systemtime
						send.Call(d.child, 0x1001, 0, uintptr(unsafe.Pointer(&t)))
						if d.kind == "time" {
							notify(d.id, fmt.Sprintf("%02d:%02d", t.Hour, t.Minute))
						} else {
							notify(d.id, fmt.Sprintf("%04d-%02d-%02d", t.Year, t.Month, t.Day))
						}
					}
				}
			}
		}
	}
	result, _, _ := defSubclass.Call(hwnd, msg, wp, lp)
	return result
}

func (d *winControl) text() string {
	n, _, _ := textLength.Call(d.child)
	b := make([]uint16, n+1)
	getText.Call(d.child, uintptr(unsafe.Pointer(&b[0])), n+1)
	return strings.ReplaceAll(windows.UTF16ToString(b), "\r\n", "\n")
}
func (d *winControl) apply(p propertiesState, write bool) error {
	d.h.RunOnWindow(func() {
		d.updating = true
		defer func() { d.updating = false }()
		on := uintptr(1)
		if p.Disabled {
			on = 0
		}
		enable.Call(d.child, on)
		name := "Explorer"
		if p.Dark {
			name = "DarkMode_Explorer"
		}
		theme.Call(d.child, uintptr(unsafe.Pointer(wide(name))), 0)
		d.size = p.FontSize
		d.setFont()
		switch p.Kind {
		case "button", "floating", "checkbox", "switch":
			setText.Call(d.child, uintptr(unsafe.Pointer(wide(p.Label))))
			if write && (p.Kind == "checkbox" || p.Kind == "switch") {
				var c uintptr
				if p.Value == "true" {
					c = 1
				}
				send.Call(d.child, 0xf1, c, 0)
			}
		case "text", "textarea", "search", "password":
			send.Call(d.child, 0x1501, 0, uintptr(unsafe.Pointer(wide(p.Placeholder))))
			if write && p.Value != d.text() {
				s := strings.ReplaceAll(p.Value, "\n", "\r\n")
				setText.Call(d.child, uintptr(unsafe.Pointer(wide(s))))
			}
		case "slider", "progress":
			if write {
				f, _ := fraction(p.Value)
				v := uintptr(f*1000 + .5)
				if p.Kind == "slider" {
					send.Call(d.child, 0x405, 1, v)
				} else {
					send.Call(d.child, 0x402, v, 0)
				}
			}
		case "select":
			send.Call(d.child, 0x14b, 0, 0)
			for _, o := range p.Options {
				send.Call(d.child, 0x143, 0, uintptr(unsafe.Pointer(wide(o))))
			}
			i, _ := strconv.Atoi(p.Value)
			send.Call(d.child, 0x14e, uintptr(i), 0)
		case "calendar", "date", "time":
			if !write || p.Value == "" {
				return
			}
			t, _ := date(p.Value)
			if p.Kind == "time" {
				v, _ := time.Parse("15:04", p.Value)
				t = time.Date(2000, 1, 1, v.Hour(), v.Minute(), 0, 0, time.Local)
			}
			st := windows.Systemtime{Year: uint16(t.Year()), Month: uint16(t.Month()), Day: uint16(t.Day()), Hour: uint16(t.Hour()), Minute: uint16(t.Minute())}
			send.Call(d.child, 0x1002, 0, uintptr(unsafe.Pointer(&st)))
		}
	})
	return nil
}

func (d *winControl) setFont() {
	size := d.size
	if size <= 0 {
		size = 14
	}
	font, _, _ := createFont.Call(uintptr(-int(size*d.scale)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(wide("Segoe UI"))))
	if font != 0 {
		send.Call(d.child, 0x30, font, 1)
		if d.font != 0 {
			deleteObject.Call(d.font)
		}
		d.font = font
	}
}

func (d *winControl) place(b Bounds) {
	d.h.RunOnWindow(func() {
		c, r := b.Clip, b.Frame
		if c.Empty() {
			show.Call(d.container, 0)
			return
		}
		if d.scale != b.Scale {
			d.scale = b.Scale
			d.setFont()
		}
		moveWindow.Call(d.container, uintptr(c.Min.X), uintptr(c.Min.Y), uintptr(c.Dx()), uintptr(c.Dy()), 1)
		offset := r.Min.Sub(c.Min)
		height := r.Dy()
		if d.kind == "select" {
			height += int(240 * b.Scale)
		}
		moveWindow.Call(d.child, uintptr(offset.X), uintptr(offset.Y), uintptr(r.Dx()), uintptr(height), 1)
		show.Call(d.container, 4)
	})
}
func (d *winControl) handle(f func(uintptr)) error {
	d.h.RunOnWindow(func() { f(d.child) })
	return nil
}
func (d *winControl) focus() error { return d.handle(func(h uintptr) { setFocus.Call(h) }) }
func (d *winControl) close() {
	d.h.RunOnWindow(func() {
		controls.Delete(d.container)
		removeSubclass.Call(d.container, wndProc, 1)
		destroyWindow.Call(d.container)
		if d.font != 0 {
			deleteObject.Call(d.font)
		}
	})
}
