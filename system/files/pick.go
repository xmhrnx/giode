package files

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	_ "image/gif"
	_ "image/png"

	_ "golang.org/x/image/webp"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/optin"
	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/internal/platform/picker"
)

// PickOptions configures Pick.
type PickOptions struct {
	// Types limits the files offered, as MIME types ("application/pdf",
	// "image/*") or extensions ("md", ".txt"). Empty allows any file.
	Types []string
	// Multiple lets the user pick several files.
	Multiple bool
}

// commonExts expands MIME wildcards, which the pickers take as
// extensions.
var commonExts = map[string][]string{
	"image": {".png", ".jpg", ".jpeg", ".gif", ".webp", ".heic", ".heif", ".bmp"},
	"audio": {".mp3", ".wav", ".m4a", ".aac", ".ogg", ".flac", ".opus"},
	"video": {".mp4", ".mov", ".webm", ".mkv", ".m4v"},
	"text":  {".txt", ".md", ".csv", ".json", ".html", ".xml"},
}

// pickExtensions converts PickOptions.Types to extensions.
func pickExtensions(types []string) []string {
	var exts []string
	for _, t := range types {
		t = strings.ToLower(strings.TrimSpace(t))
		switch {
		case t == "" || t == "*/*":
			return nil
		case strings.HasSuffix(t, "/*"):
			exts = append(exts, commonExts[strings.TrimSuffix(t, "/*")]...)
		case strings.Contains(t, "/"):
			for ext, kt := range platform.KnownTypes {
				if strings.HasPrefix(kt, t) {
					exts = append(exts, ext)
				}
			}
			if e, _ := mime.ExtensionsByType(t); len(e) > 0 {
				exts = append(exts, e...)
			}
		default:
			if !strings.HasPrefix(t, ".") {
				t = "." + t
			}
			exts = append(exts, t)
		}
	}
	return exts
}

// Pick shows the platform's file picker (see Open) and returns
// the picked files with their names, types and sizes - the display name
// and size from the picker on Android and iOS, from the file itself on
// desktops. It returns ErrCanceled when the user closes the picker.
//
//	picked, err := files.Pick(ctx, app, files.PickOptions{Types: []string{"image/*", "application/pdf"}, Multiple: true})
func Pick(ctx context.Context, a *app.App, opts PickOptions) ([]app.PickedFile, error) {
	exts := pickExtensions(opts.Types)
	var raw []io.ReadCloser
	if opts.Multiple {
		fs, err := OpenMany(ctx, a, Filter{Extensions: exts})
		if err != nil {
			return nil, err
		}
		raw = fs
	} else {
		f, err := Open(ctx, a, Filter{Extensions: exts})
		if err != nil {
			return nil, err
		}
		raw = []io.ReadCloser{f}
	}
	files := make([]app.PickedFile, len(raw))
	for i, f := range raw {
		files[i] = describe(f)
	}
	return files, nil
}

// describe fills in what's known about a picked file.
func describe(f io.ReadCloser) app.PickedFile {
	p := app.PickedFile{ReadCloser: f, Size: -1}
	switch v := f.(type) {
	case *os.File:
		p.Name = filepath.Base(v.Name())
		if abs, err := filepath.Abs(v.Name()); err == nil {
			p.Path = abs
		}
		if st, err := v.Stat(); err == nil {
			p.Size = st.Size()
		}
	case interface {
		Name() string
		Size() int64
	}:
		// The pickers' files on Android and iOS.
		p.Name = filepath.Base(v.Name())
		if s := v.Size(); s >= 0 {
			p.Size = s
		}
	}
	if t := platform.MIMEType(filepath.Ext(p.Name)); t != "" {
		p.MIME = t
		return p
	}
	// Sniff the content, keeping what was read.
	br := bufio.NewReaderSize(f, 512)
	head, _ := br.Peek(512)
	p.MIME = http.DetectContentType(head)
	p.ReadCloser = struct {
		io.Reader
		io.Closer
	}{br, f}
	return p
}

// PhotoSource selects where PickPhoto takes the photo from.
type PhotoSource int

const (
	// PhotoLibrary picks an existing photo: the system photo picker on
	// Android, an image file elsewhere.
	PhotoLibrary PhotoSource = iota
	// Camera takes a new photo with the camera: Android, and iOS when
	// the app's Info.plist has NSCameraUsageDescription. It needs the
	// github.com/xmhrnx/giode/v2/media/takephoto package imported, so that
	// only apps that take photos carry the camera code.
	Camera
)

// PhotoOptions configures PickPhoto.
type PhotoOptions struct {
	Source PhotoSource
	// MaxSide scales the photo down so its longer side is at most this
	// many pixels; 0 keeps its size.
	MaxSide int
}

// PickPhoto lets the user pick a photo (or take one, with Camera) and
// returns it as a JPEG, scaled to MaxSide and rotated upright. On
// Android it uses the system photo picker (Android 13+, or the image
// picker before that) and decodes HEIC there, so HEIC never reaches the
// app. On desktops it picks an image file (JPEG, PNG, GIF, WebP) and
// re-encodes it. It blocks until the user decides: call it from a
// goroutine. It returns ErrCanceled when the user backs out.
func PickPhoto(ctx context.Context, a *app.App, opts PhotoOptions) (app.PickedFile, error) {
	if opts.Source == Camera && !optin.TakePhotoLinked {
		return app.PickedFile{}, platform.NotLinked("takephoto")
	}
	p, err := picker.PickPhoto(ctx, apphost.Of(a), opts.MaxSide, opts.Source == Camera)
	if errors.Is(err, picker.ErrUseFallback) {
		return photoFromFile(ctx, a, opts)
	}
	if err != nil {
		return app.PickedFile{}, err
	}
	return jpegFile(p.Name, p.JPEG), nil
}

// photoFromFile is PickPhoto through the file picker, decoding and
// re-encoding in Go.
func photoFromFile(ctx context.Context, a *app.App, opts PhotoOptions) (app.PickedFile, error) {
	if opts.Source == Camera {
		return app.PickedFile{}, app.ErrNotSupported
	}
	files, err := Pick(ctx, a, PickOptions{Types: []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}})
	if err != nil {
		return app.PickedFile{}, err
	}
	f := files[0]
	defer f.Close()
	data, err := picker.ToJPEG(f, opts.MaxSide)
	if err != nil {
		return app.PickedFile{}, err
	}
	return jpegFile(f.Name, data), nil
}

// jpegFile wraps JPEG bytes as a app.PickedFile named after the source.
func jpegFile(name string, data []byte) app.PickedFile {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	if base == "" {
		base = "photo"
	}
	return app.PickedFile{
		ReadCloser: io.NopCloser(bytes.NewReader(data)),
		Name:       base + ".jpg",
		MIME:       "image/jpeg",
		Size:       int64(len(data)),
	}
}
