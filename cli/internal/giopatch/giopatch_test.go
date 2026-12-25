package giopatch

import (
	"errors"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestPrepare patches the Gio version giode builds with and checks the
// build resolves gioui.org to the patched copy. It needs the module in
// the module cache or a reachable proxy.
func TestPrepare(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command")
	}
	app := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("GOFLAGS", "-mod=mod")
	write := func(name, s string) {
		if err := os.WriteFile(filepath.Join(app, name), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/app\n\ngo 1.24\n\nrequire gioui.org v0.10.3\n")
	write("main.go", "package main\n\nimport _ \"gioui.org/app\"\n\nfunc main() {}\n")
	if out, err := exec.Command("sh", "-c", "cd "+app+" && go mod tidy").CombinedOutput(); err != nil {
		t.Skipf("can't fetch Gio: %v\n%s", err, out)
	}
	t.Setenv("GOFLAGS", "")

	modfile, cleanup, err := Prepare(app, All)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	cmd := exec.Command("go", "list", "-modfile="+modfile, "-f", "{{.Dir}}", "gioui.org/app")
	cmd.Dir = app
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	dir := strings.TrimSpace(string(out))
	if !strings.Contains(dir, filepath.Join("giode", "gio")) {
		t.Fatalf("gioui.org/app resolved to %s, not the patched copy", dir)
	}
	src, err := os.ReadFile(filepath.Join(dir, "os_android.go"))
	if err != nil {
		t.Fatal(err)
	}
	win, err := os.ReadFile(filepath.Join(dir, "os_windows.go"))
	if err != nil || !strings.Contains(string(win), "giodeEraseBackground(uintptr(hwnd), wParam)") {
		t.Errorf("os_windows.go doesn't fill the background before the first frame (%v)", err)
	}
	for _, want := range []string{"windows.Margins{1, 1, 1, 1}", "giodeDarkFrame(uintptr(w.hwnd))"} {
		if !strings.Contains(string(win), want) {
			t.Errorf("os_windows.go lacks %q", want)
		}
	}
	for _, want := range []string{"giode: ask for the next frame", "func snippetsAgree", "giodeKeyboardEdit = time.Now()", "if !ok {\n\t\t// giode: only a new window's newWindow waits"} {
		if !strings.Contains(string(src), want) {
			t.Errorf("os_android.go lacks %q", want)
		}
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "os_android.go", src, 0); err != nil {
		t.Errorf("patched os_android.go doesn't parse: %v", err)
	}
	// iOS draws at the view's new size when the keyboard comes or goes,
	// and never stretches a frame.
	for file, want := range map[string]string{
		"os_ios.m":           "[CATransaction setDisableActions:YES];",
		"metal_ios.go":       "l.contentsGravity = kCAGravityTopLeft;",
		"os_ios.go":          "if cstr != 0 {\n\t\tdefer C.CFRelease(cstr)",
		"GioView.java":       "editor.imeOptions |= EditorInfo.IME_ACTION_DONE;",
		"giode_returnkey.go": "func GiodeSetReturnKeyDone(done bool)",
		// Trackpad pinches, as Ctrl or Cmd and the wheel.
		"giode_pinch.go":         "func giodePinchEvent(",
		"os_macos.m":             "- (void)magnifyWithEvent:(NSEvent *)event {",
		"os_macos.go":            "func gio_giodeMagnify(",
		"giode_pinch_wayland.go": "func giode_onPinchUpdate(",
		"os_wayland.go":          "giodePinchBind(s)",
		"giode_pinch_x11.go":     "static int giode_xi_init(Display *dpy, Window win) {",
		"os_x11.go":              "w.giodeXIEvent(xev)",
		"giode_nogofont.go":      "var GiodeDecorationFonts func() []font.FontFace",
		// HDR surfaces.
		"d3d11_windows.go":       "giodeHDRSwapChain(w, dev, hwnd)",
		"metal_darwin.go":        "giodeSetupHDR(w, layer)",
		"egl_android.go":         "giodeNewHDRContext(w)",
		"os_android.go":          "func Java_org_gioui_GioView_giodeHDRChanged(",
		"window.go":              "w.giodeSwitchHDR()",
		"egl_windows.go":         "giodeNewHDRContext(w)",
		"egl_wayland.go":         "giodeNewHDRContext(w)",
		"gl_macos.go":            "c.giodeReleaseHDR()",
		"giode_hdr_macos.m":      "setWantsExtendedDynamicRangeOpenGLSurface:",
		"giode_color_wayland.go": "func giode_",
	} {
		if b, err := os.ReadFile(filepath.Join(dir, file)); err != nil || !strings.Contains(string(b), want) {
			t.Errorf("%s lacks %q (%v)", file, want, err)
		}
	}

	// macOS windows keep the options applied to them.
	if b, err := os.ReadFile(filepath.Join(dir, "os_macos.go")); err != nil || !strings.Contains(string(b), "	w.config.Decorated = cnf.Decorated\n	w.config.TopMost = cnf.TopMost\n	w.ProcessEvent(ConfigEvent{Config: w.config})\n}\n") {
		t.Errorf("os_macos.go doesn't store the applied options (%v)", err)
	}

	// Apple's and Android's files don't build here, but parse.
	for _, file := range []string{"gl_macos.go", "giode_hdr_macos.go", "metal_darwin.go", "giode_hdr_metal_darwin.go", "egl_android.go", "giode_hdr_android.go"} {
		if _, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, file), nil, 0); err != nil {
			t.Errorf("patched %s doesn't parse: %v", file, err)
		}
	}

	x11, err := os.ReadFile(filepath.Join(dir, "os_x11.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"w.giodeDestroy = &DestroyEvent{Err: err}",
		"if e := w.giodeDestroy; e != nil {",
		"func (X11ViewEvent) GiodeChildViews() bool",
	} {
		if !strings.Contains(string(x11), want) {
			t.Errorf("missing X11 child window lifecycle patch %q", want)
		}
	}

	// iOS reports the keyboard as a bottom inset rather than shrinking
	// the view, and can log what the keyboard sends.
	for _, want := range []string{"params.bottom = MAX(insets.bottom, _keyboardHeight)*scale;", "os_ios.m:giodeKeyLog()", "os_ios.m:// giode: the view keeps its full height",
		// Keyboard hints, with giode's plain flag.
		"w.giodeSetInputHint(h)", "os_ios.m:- (UIKeyboardType)keyboardType {", "os_ios.m:void giodeSetInputHint(CFTypeRef viewRef, int hint) {",
		"os_android.go:mode &^= 0x80", "os_android.go:| 0x80000"} {
		file := "os_ios.go"
		if f, w, ok := strings.Cut(want, ":"); ok && (strings.HasSuffix(f, ".m") || strings.HasSuffix(f, ".go")) {
			file, want = f, w
		}
		if b, err := os.ReadFile(filepath.Join(dir, file)); err != nil || !strings.Contains(string(b), want) {
			t.Errorf("%s lacks %q (%v)", file, want, err)
		}
	}

	// gioui.org/shader picks the simulator's Metal libraries in
	// simulator builds on any architecture.
	cmd = exec.Command("go", "list", "-modfile="+modfile, "-f", "{{.Dir}}", "gioui.org/shader/gio")
	cmd.Dir = app
	out, err = cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	shaderDir := strings.TrimSpace(string(out))
	if !strings.Contains(shaderDir, filepath.Join("giode", "gio-shader")) {
		t.Fatalf("gioui.org/shader/gio resolved to %s, not the patched copy", shaderDir)
	}
	shaders, err := os.ReadFile(filepath.Join(shaderDir, "shaders.go"))
	if err != nil || !strings.Contains(string(shaders), `runtime.GOARCH == "amd64" || giodeIOSSimulator`) || strings.Contains(string(shaders), "if runtime.GOARCH == \"amd64\" {") {
		t.Errorf("gioui.org/shader/gio doesn't pick the simulator's libraries by tag (%v)", err)
	}
	for _, tags := range []string{"", TagIOSSimulator} {
		cmd = exec.Command("go", "build", "-modfile="+modfile, "-tags="+tags, "gioui.org/shader/gio")
		cmd.Dir = app
		cmd.Env = append(os.Environ(), "GOOS=ios", "GOARCH=arm64", "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("the patched shaders don't build with tags %q: %v\n%s", tags, err, out)
		}
	}

	if _, err := os.Stat(filepath.Join(app, "go.mod")); err != nil {
		t.Error(err)
	}
	if b, _ := os.ReadFile(filepath.Join(app, "go.mod")); strings.Contains(string(b), "replace") {
		t.Error("the app's go.mod was changed")
	}

	// The underlay and file drag hooks build on the platforms buildable here.
	write("main.go", `package main

import "gioui.org/app"

func main() {
	app.GiodeSetUnderlay(func(t app.GiodeTarget) { _, _ = t.Framebuffer, t.HDR }, true)
	app.GiodeSetUnderlayHooks(func() {}, func(app.GiodeTarget) {})
	app.GiodeSetFileDrag(func(kind int, x, y float32, uris string) {})
	app.GiodeSetBackground(0x11, 0x22, 0x33, true)
	app.GiodeSetReturnKeyDone(true)
	new(app.Window).GiodeInject(nil)
	new(app.Window).GiodeSetHDR(true)
	app.GiodeStartDrag([]string{"/tmp/a"}, "text", func(bool) {})
	app.GiodeSetA11yProvider(nil)
}
`)
	envs := [][]string{{"GOOS=windows"}, {"GOOS=js", "GOARCH=wasm"}}
	// Gio's Linux backends are cgo: they build on Linux, with the
	// X11, Wayland and xkbcommon headers.
	if runtime.GOOS == "linux" && exec.Command("pkg-config", "--exists", "x11", "wayland-client", "xkbcommon", "egl").Run() == nil {
		envs = append(envs, []string{"GOOS=linux"})
	} else {
		t.Log("not building for Linux: needs Linux with Gio's development packages")
	}
	// Android's need its NDK.
	if cc, _ := filepath.Glob(filepath.Join(os.Getenv("ANDROID_NDK_HOME"), "toolchains/llvm/prebuilt/*/bin/aarch64-linux-android24-clang")); os.Getenv("ANDROID_NDK_HOME") != "" && len(cc) > 0 {
		envs = append(envs, []string{"GOOS=android", "GOARCH=arm64", "CGO_ENABLED=1", "CC=" + cc[0]})
	} else {
		t.Log("not building for Android: needs ANDROID_NDK_HOME")
	}
	for _, env := range envs {
		cmd := exec.Command("go", "build", "-modfile="+modfile, "-o", os.DevNull, ".")
		cmd.Dir = app
		cmd.Env = append(os.Environ(), env...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%v: %v\n%s", env, err, out)
		}
	}

	// Without the Go fonts.
	list := exec.Command("go", "list", "-modfile="+modfile, "-tags="+TagNoGoFont, "-deps", ".")
	list.Dir = app
	if out, err := list.CombinedOutput(); err != nil || strings.Contains(string(out), "gofont") {
		t.Errorf("Go fonts in an app with %s (%v)\n%s", TagNoGoFont, err, out)
	}
	vet := exec.Command("go", "build", "-modfile="+modfile, "-tags="+TagNoGoFont, "-o", os.DevNull, ".")
	vet.Dir = app
	if out, err := vet.CombinedOutput(); err != nil {
		t.Errorf("building with %s: %v\n%s", TagNoGoFont, err, out)
	}

	// A second build reuses the copy.
	m2, c2, err := Prepare(app, All)
	if err != nil {
		t.Fatal(err)
	}
	c2()
	_ = m2
}

// TestPrepare_NotModuleMode skips the patch when go isn't in module
// mode, where -modfile is refused.
func TestPrepare_NotModuleMode(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command")
	}
	t.Setenv("GO111MODULE", "off")
	_, _, err := Prepare(t.TempDir(), Android)
	if !errors.Is(err, ErrSkipped) {
		t.Errorf("GO111MODULE=off: %v, want ErrSkipped", err)
	}
}

func TestApply_MismatchSkips(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "app"), 0o755)
	os.WriteFile(filepath.Join(dir, "app", "os_android.go"), []byte("package app\n"), 0o644)
	err := apply(dir, Android)
	if err == nil || !strings.Contains(err.Error(), ErrSkipped.Error()) {
		t.Errorf("apply to other code: %v, want ErrSkipped", err)
	}
}

// Exercise the Windows patch order even when the example module used
// in TestPrepare cannot fetch optional Gio test dependencies.
func TestWindowsFrameOrder(t *testing.T) {
	dir, err := exec.Command("go", "list", "-f", "{{.Dir}}", "gioui.org/app").Output()
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(dir)), "os_windows.go"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "app"), 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "app", "os_windows.go")
	if err := os.WriteFile(path, src, 0644); err != nil {
		t.Fatal(err)
	}
	for _, p := range All {
		if p.file == "app/os_windows.go" {
			if err := apply(root, []patch{p}); err != nil {
				t.Fatal(err)
			}
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "f(win.w, uintptr(w.hwnd))\n\t\t}\n\t\tw.Configure(options)") {
		t.Error("frame hook must run before initial configuration shows the window")
	}
	style := strings.Index(s, "windows.SetWindowLong(w.hwnd, windows.GWL_STYLE, style)")
	move := strings.Index(s, "windows.SetWindowPos(w.hwnd, hwndAfter, x, y, width, height, swpStyle)")
	show := strings.Index(s, "windows.ShowWindow(w.hwnd, showMode)")
	if style < 0 || move <= style || show <= move {
		t.Error("caption style must be restored before SWP_FRAMECHANGED and ShowWindow")
	}
}
