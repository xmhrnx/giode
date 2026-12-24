package giopatch

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// patchedGio copies the Gio giode builds with into a new directory, with
// patches applied.
func patchedGio(t *testing.T, patches []patch) string {
	t.Helper()
	m, err := findModule(".", gioModule)
	if err != nil {
		t.Skipf("no Gio source: %v", err)
	}
	dir := filepath.Join(t.TempDir(), "gio")
	if err := copyTree(m.Dir, dir); err != nil {
		t.Fatal(err)
	}
	if err := apply(dir, modulePatches(patches, gioModule)); err != nil {
		t.Fatal(err)
	}
	return dir
}

func read(t *testing.T, elem ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(elem...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Without HDR, frames end the way they do in Gio: the code for its own
// surfaces and its gamma step are untouched, and the new one is only
// reached with a linear surface.
func TestHDRLeavesSDRCode(t *testing.T) {
	m, err := findModule(".", gioModule)
	if err != nil {
		t.Skipf("no Gio source: %v", err)
	}
	dir := patchedGio(t, All)
	section := func(s, from, to string) string {
		_, s, ok := strings.Cut(s, from)
		if !ok {
			t.Fatalf("no %q", from)
		}
		s, _, _ = strings.Cut(s, to)
		return s
	}
	for _, c := range []struct{ file, from, to string }{
		{"gpu/internal/opengl/srgb.go", "func (s *SRGBFBO) Blit() {", "\n}\n"},
		{"gpu/internal/opengl/srgb.go", "blitFSrc = `", "`"},
		{"internal/egl/egl.go", "func createSurface(", "\n}\n"},
		{"internal/egl/egl.go", "func NewContext(", "\n}\n"},
	} {
		if section(read(t, m.Dir, c.file), c.from, c.to) != section(read(t, dir, c.file), c.from, c.to) {
			t.Errorf("%s: %s was changed", c.file, c.from)
		}
	}
	gl := read(t, dir, "gpu/internal/opengl/opengl.go")
	if !strings.Contains(gl, "if b.giodeOut.linear {\n\t\t\tb.giodeBlitLinear()\n\t\t} else {\n\t\t\tb.sRGBFBO.Blit()\n\t\t}") {
		t.Error("the gamma step isn't Gio's for sRGB surfaces")
	}
	// Each platform tries HDR first only when asked, and goes on to its
	// usual surface when that fails.
	for file, want := range map[string]string{
		"app/egl_windows.go": "if w.w.giodeWantHDR() {\n\t\t\t\tif ctx, err := giodeNewHDRContext(w); err == nil {\n\t\t\t\t\treturn ctx, nil\n\t\t\t\t}\n\t\t\t}",
		"app/egl_wayland.go": "if w.w.giodeWantHDR() {\n\t\t\tif ctx, err := giodeNewHDRContext(w); err == nil {\n\t\t\t\treturn ctx, nil\n\t\t\t}\n\t\t}\n\t\tw.giodeColorReset()",
		"app/gl_macos.go":    "giodeCreateContext(w, func() C.CFTypeRef { return C.gio_createGLContext() })",
	} {
		if !strings.Contains(read(t, dir, file), want) {
			t.Errorf("%s lacks %q", file, want)
		}
	}
}

// hdrLab builds the test's compositor and apps, against patched Gio with a
// floating point framebuffer standing in for the window surfaces Mesa's
// software renderer doesn't have.
type hdrLab struct {
	dir, compositor string
	env             []string
	// app draws over an underlay, as patched, and with the stand-in; plain
	// and patched draw UI alone, with plain and patched Gio.
	app, floatApp, plain, patched string
}

func newHDRLab(t *testing.T) *hdrLab {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("needs Linux")
	}
	if err := exec.Command("pkg-config", "--exists", "wayland-server", "wayland-client", "wayland-egl", "wayland-cursor", "x11", "xkbcommon", "xkbcommon-x11", "egl", "glesv2").Run(); err != nil {
		t.Skip("needs the Wayland, EGL and GLES development packages")
	}
	l := &hdrLab{dir: t.TempDir()}
	run := filepath.Join(l.dir, "run")
	if err := os.Mkdir(run, 0o700); err != nil {
		t.Fatal(err)
	}
	l.env = append(os.Environ(), "XDG_RUNTIME_DIR="+run, "LIBGL_ALWAYS_SOFTWARE=1", "WAYLAND_DEBUG=", "GOFLAGS=-mod=mod", "GOWORK=off")
	l.compositor = filepath.Join(l.dir, "compositor")
	flags, err := exec.Command("pkg-config", "--cflags", "--libs", "wayland-server").Output()
	if err != nil {
		t.Fatal(err)
	}
	m, err := findModule(".", gioModule)
	if err != nil {
		t.Skipf("no Gio source: %v", err)
	}
	args := []string{
		"-o", l.compositor, "testdata/hdr/compositor.c",
		filepath.Join(m.Dir, "app/wayland_xdg_shell.c"), "files/wayland_color_management.c",
	}
	args = append(append(args, strings.Fields(string(flags))...), "-lm")
	if out, err := exec.Command("cc", args...).CombinedOutput(); err != nil {
		t.Fatalf("building the compositor: %v\n%s", err, out)
	}

	all := patchedGio(t, All)
	float := patchedGio(t, append(slices.Clone(All),
		patch{file: "app/giode_test_float.go", new: read(t, "testdata/hdr/float_wayland.go.txt")},
		// An 8 bit configuration, which there is.
		patch{file: "internal/egl/giode_hdr.go", old: "= 0x333B", new: "= 0x333A"},
		patch{file: "internal/egl/giode_hdr.go", all: true, old: "_SIZE, 16,", new: "_SIZE, 8,"},
		patch{file: "internal/egl/giode_hdr.go", old: "bits != 16", new: "bits != 8"},
		// Have the surface's alpha filled in, as on Windows.
		patch{file: "app/giode_color_wayland.go", old: "	w.giodeColorApply()\n	d.space", new: "	w.giodeColorApply()\n	d.alpha = true\n	d.space"},
		// Fail to make the surface, or to present its frames.
		patch{file: "internal/egl/giode_hdr.go", old: "	surf := eglCreateWindowSurface(", new: "	if os.Getenv(\"HDR_FAIL\") == \"surface\" {\n		attribs = append(attribs[:0], 0x7fff, 1, _EGL_NONE)\n	}\n	surf := eglCreateWindowSurface("},
		patch{file: "internal/egl/giode_hdr.go", old: "	\"fmt\"\n", new: "	\"fmt\"\n	\"os\"\n"},
		patch{file: "app/giode_wayland_egl.go", old: "	return c.Context.Present()", new: "	if c.giodeHDR() && os.Getenv(\"HDR_FAIL\") == \"present\" {\n		return errors.New(\"no\")\n	}\n	return c.Context.Present()"},
		patch{file: "app/giode_wayland_egl.go", old: "package app\n", new: "package app\n\nimport (\n	\"errors\"\n	\"os\"\n)\n"},
	))
	none := patchedGio(t, nil)
	t.Run("build", func(t *testing.T) {
		for _, b := range []struct {
			bin       *string
			file, gio string
		}{
			{&l.app, "app.go.txt", all},
			{&l.floatApp, "app.go.txt", float},
			{&l.plain, "plain.go.txt", none},
		} {
			t.Run(filepath.Base(b.file), func(t *testing.T) {
				t.Parallel()
				*b.bin = l.build(t, b.file, b.gio)
			})
		}
	})
	if t.Failed() {
		t.FailNow()
	}
	l.patched = l.build(t, "plain.go.txt", all)
	return l
}

// build builds the app in testdata's file against the Gio in dir.
func (l *hdrLab) build(t *testing.T, file, gio string) string {
	t.Helper()
	src, err := os.MkdirTemp(l.dir, "app")
	if err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]string{
		"main.go": read(t, "testdata/hdr", file),
		"go.mod":  "module example.com/hdr\n\ngo 1.24\n\nrequire gioui.org v0.10.2\n\nreplace gioui.org => " + quote(gio) + "\n",
		"go.sum":  read(t, gio, "go.sum"),
	} {
		if err := os.WriteFile(filepath.Join(src, name), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(src, "app")
	cmd := exec.Command("go", "build", "-tags", "nox11", "-o", bin, ".")
	cmd.Dir, cmd.Env = src, l.env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building %s: %v\n%s", file, err, out)
	}
	return bin
}

// process is a running program whose output lines tests wait for.
type process struct {
	t     *testing.T
	name  string
	in    io.Writer
	lines chan string
	seen  []string
}

func (l *hdrLab) start(t *testing.T, name string, env []string, bin string, args ...string) *process {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Env = append(slices.Clone(l.env), env...)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	r, w := io.Pipe()
	cmd.Stdout, cmd.Stderr = w, w
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	p := &process{t: t, name: name, in: in, lines: make(chan string, 10000)}
	go func() {
		defer close(p.lines)
		for s := bufio.NewScanner(r); s.Scan(); {
			p.lines <- s.Text()
		}
	}()
	t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
		w.Close()
	})
	return p
}

func (p *process) send(s string) {
	p.t.Helper()
	if _, err := fmt.Fprintln(p.in, s); err != nil {
		p.t.Fatalf("%s: %v\n%s", p.name, err, strings.Join(p.seen, "\n"))
	}
}

// wait returns the next line with prefix.
func (p *process) wait(prefix string) string {
	p.t.Helper()
	timeout := time.After(20 * time.Second)
	for {
		select {
		case s, ok := <-p.lines:
			if !ok {
				p.t.Fatalf("%s ended before %q:\n%s", p.name, prefix, strings.Join(p.seen, "\n"))
			}
			p.seen = append(p.seen, s)
			if strings.HasPrefix(s, prefix) {
				return s
			}
		case <-timeout:
			p.t.Fatalf("%s: no %q:\n%s", p.name, prefix, strings.Join(p.seen, "\n"))
		}
	}
}

// drain takes the lines there are, once no more have come for a while.
func (p *process) drain() []string {
	from := len(p.seen)
	for {
		select {
		case s, ok := <-p.lines:
			if !ok {
				return p.seen[from:]
			}
			p.seen = append(p.seen, s)
		case <-time.After(300 * time.Millisecond):
			return p.seen[from:]
		}
	}
}

func (l *hdrLab) compose(t *testing.T, socket string, args ...string) *process {
	t.Helper()
	c := l.start(t, "compositor", nil, l.compositor, append([]string{socket}, args...)...)
	c.wait("ready")
	return c
}

const sdrPixels = "pixels 255 128 188 gl error 0"

// TestHDR runs a window on a compositor that tells what it's given.
func TestHDR(t *testing.T) {
	l := newHDRLab(t)
	t.Run("switch", l.testSwitch)
	t.Run("unavailable", l.testUnavailable)
	t.Run("plain", l.testPlain)
}

// testSwitch switches a window to HDR and back, and checks what it's drawn
// with, what the compositor is told, and what the underlay is.
func (l *hdrLab) testSwitch(t *testing.T) {
	for _, c := range []struct {
		mode, target, moved string
		pixels              []float64
	}{
		// SDR white, 200 cd/m² of 1000, is 1.0; sRGB's 0x80 is 0.216.
		{
			"linear", "target hdr=true space=1 white=200 peak=1000", "target hdr=true space=1 white=100 peak=600",
			[]float64{1, 0.216, 4},
		},
		// SDR white is 203/80. The peak, 5 and 6 times it, is in its terms.
		{
			"scrgb", "target hdr=true space=2 white=203 peak=1015", "target hdr=true space=2 white=203 peak=1218",
			[]float64{2.5375, 0.548, 4},
		},
	} {
		t.Run(c.mode, func(t *testing.T) {
			comp := l.compose(t, "wl-"+c.mode, c.mode, "float")
			app := l.start(t, "app", []string{"WAYLAND_DISPLAY=wl-" + c.mode}, l.floatApp)
			if s := app.wait("pixels"); s != sdrPixels {
				t.Errorf("SDR frame: %s, want %s", s, sdrPixels)
			}
			app.wait("target hdr=false space=0 white=200 peak=1000")
			sdr := comp.wait("frame 8bit none")

			for range 2 {
				app.drain()
				comp.drain()
				app.send("hdr on")
				app.wait("release")
				app.wait(c.target)
				s := app.wait("pixels")
				var v, a [3]float64
				if _, err := fmt.Sscanf(s, "pixels %f/%f %f/%f %f/%f gl error 0", &v[0], &a[0], &v[1], &a[1], &v[2], &a[2]); err != nil || a != [3]float64{1, 1, 1} {
					t.Fatalf("HDR frame: %s", s)
				}
				for i, want := range c.pixels {
					if math.Abs(v[i]-want) > want/100 {
						t.Errorf("HDR frame: %s, want %v", s, c.pixels)
					}
				}
				// The first frame of the new surface has its description.
				if s := comp.wait("frame"); !strings.HasPrefix(s, "frame 8bit "+c.mode) {
					t.Errorf("compositor after switching: %s", s)
				}

				comp.send("display 100 600")
				app.wait(c.moved)
				comp.send("display 200 1000")
				app.wait(c.target)
				if s := strings.Join(app.drain(), "\n"); strings.Contains(s, "release") {
					t.Error("the context was made again for another display")
				}
				comp.drain()

				app.send("hdr off")
				app.wait("release")
				app.wait("target hdr=false space=0 white=200 peak=1000")
				if s := app.wait("pixels"); s != sdrPixels {
					t.Errorf("SDR frame after HDR: %s, want %s", s, sdrPixels)
				}
				if s := comp.wait("frame"); s != sdr {
					t.Errorf("compositor after switching back: %s, want %s", s, sdr)
				}
			}
		})
	}
}

// testUnavailable asks for HDR where there's none: the window keeps its
// context and surface, or gets the usual one again, and goes on drawing.
func (l *hdrLab) testUnavailable(t *testing.T) {
	for _, c := range []struct {
		name, bin, mode, format string
		kept                    bool
	}{
		{"protocol", l.app, "none", "float", true},
		{"config", l.app, "linear", "8bit", true},
		{"surface", l.floatApp, "linear", "float", false},
		{"present", l.floatApp, "linear", "float", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			comp := l.compose(t, "wl-"+c.name, c.mode, c.format)
			app := l.start(t, "app", []string{"WAYLAND_DISPLAY=wl-" + c.name, "HDR_FAIL=" + c.name}, c.bin)
			app.wait("drawn")
			sdr := comp.wait("frame")
			app.drain()
			app.send("hdr on")
			lines := app.drain()
			s := strings.Join(lines, "\n")
			if strings.Contains(s, "release") == c.kept {
				t.Errorf("context kept: %v, want %v:\n%s", !c.kept, c.kept, s)
			}
			app.send("")
			lines = append(lines, app.drain()...)
			s = strings.Join(lines, "\n")
			if strings.Contains(s, "destroyed") || !strings.Contains(s, "target hdr=false") || !slices.Contains(lines, sdrPixels) {
				t.Errorf("the window didn't go on in SDR:\n%s", s)
			}
			frames := comp.drain()
			if len(frames) == 0 || frames[len(frames)-1] != sdr {
				t.Errorf("frames %v, want %s", frames, sdr)
			}
			// It isn't tried again on every frame.
			app.send("")
			if s := strings.Join(app.drain(), "\n"); strings.Contains(s, "release") || !strings.Contains(s, "drawn") {
				t.Errorf("after falling back:\n%s", s)
			}
		})
	}
}

// testPlain compares a window's frames with plain Gio's, byte by byte.
func (l *hdrLab) testPlain(t *testing.T) {
	var frames []string
	for i, bin := range []string{l.plain, l.patched} {
		socket := fmt.Sprintf("wl-plain%d", i)
		comp := l.compose(t, socket, "linear", "float")
		l.start(t, "app", []string{"WAYLAND_DISPLAY=" + socket}, bin)
		frames = append(frames, comp.wait("frame"))
	}
	if frames[0] != frames[1] {
		t.Errorf("patched Gio draws\n%s, plain Gio\n%s", frames[1], frames[0])
	}
}
