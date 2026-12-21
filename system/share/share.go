// Package share hands text and files to the system's share sheet, the
// usual way to get something out of an app on a phone:
//
//	err := share.Share(ctx, app, share.File{Path: p, MIME: "audio/wav"})
//
// On Android it opens the system share sheet. A shared file is first
// copied into the device's Downloads folder (apps built with gogio
// can't declare the FileProvider Android otherwise needs to hand files
// to other apps), which needs Android 10 or later.
//
// On desktops, Text copies the text to the clipboard and File shows the
// file in the file manager. On iOS it opens the share sheet (a popover
// on iPad). Web browsers with Web Share support can share text, links and supported files.
//
// Start web shares from a click or tap while browser activation is current.
// Sharing a large file on native platforms may require a goroutine.
package share

import (
	"context"
	"errors"
	"strings"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform/shell"
)

// Item is something Share can hand to the system: Text, File or Files.
type Item interface {
	share(ctx context.Context, a *app.App) error
}

// Text shares text, such as a link or a note.
type Text struct {
	Text string
	// Subject is used by apps that take one, such as email. Optional.
	Subject string
	// Title heads the share sheet. Optional.
	Title string
}

// Available reports whether the platform accepts this text or link. Browsers
// check Web Share support for the payload. Desktop clipboard fallback counts.
func (t Text) Available() bool { return shell.CanShareText(t.Text, t.Subject, t.Title) }

// File shares the file at Path.
type File struct {
	Path string
	// MIME is the file's type, such as "audio/wav". Guessed from the
	// extension when empty.
	MIME string
	// Title heads the share sheet. Optional.
	Title string
}

// Files shares several files at once: the pages of a scan as
// JPEGs, a batch of exports. On desktops it shows the first in the file
// manager.
type Files struct {
	Paths []string
	// MIME is the files' common type, such as "image/jpeg". When empty
	// it's guessed from the extensions: their shared type, else the
	// shared kind ("image/*"), else any.
	MIME string
	// Title heads the share sheet. Optional.
	Title string
}

func (f Files) mimeType() string {
	if f.MIME != "" {
		return f.MIME
	}
	common := ""
	for i, p := range f.Paths {
		t := apphost.MIMEType(p)
		switch {
		case i == 0:
			common = t
		case common == t:
		case kind(common) == kind(t):
			common = kind(t) + "/*"
		default:
			return "*/*"
		}
	}
	if common == "" || common == "application/octet-stream" {
		return "*/*"
	}
	return common
}

func kind(mime string) string {
	k, _, _ := strings.Cut(mime, "/")
	return k
}

// Share hands item to the system: the share sheet on Android and iOS;
// on desktops, the clipboard for Text and the file manager for files.
func Share(ctx context.Context, a *app.App, item Item) error {
	return item.share(ctx, a)
}

func (t Text) share(ctx context.Context, a *app.App) error {
	err := shell.ShareText(ctx, apphost.Of(a), t.Text, t.Subject, t.Title)
	if errors.Is(err, shell.ErrNoShareSheet) {
		// A desktop without a share sheet: the clipboard.
		a.SetClipboard(t.Text)
		return nil
	}
	return err
}

func (f File) mimeType() string {
	if f.MIME != "" {
		return f.MIME
	}
	return apphost.MIMEType(f.Path)
}

func (f File) share(ctx context.Context, a *app.App) error {
	mime := f.mimeType()
	return shell.ShareFiles(ctx, apphost.Of(a), []shell.File{{Path: f.Path, MIME: mime}}, mime, f.Title)
}

func (f Files) share(ctx context.Context, a *app.App) error {
	files := make([]shell.File, len(f.Paths))
	for i, p := range f.Paths {
		files[i] = shell.File{Path: p, MIME: apphost.MIMEType(p)}
	}
	return shell.ShareFiles(ctx, apphost.Of(a), files, f.mimeType(), f.Title)
}
