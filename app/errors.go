package app

import (
	"io"

	"github.com/xmhrnx/giode/v2/app/host"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

// ErrCanceled is returned when the user closes a dialog, picker or
// prompt without choosing: the file dialogs of package system/files,
// an app chooser.
var ErrCanceled = platform.ErrCanceled

// ErrNotSupported is returned by features the current platform lacks.
var ErrNotSupported = host.ErrNotSupported

// ErrNotificationsOff is returned when the user turned the app's
// notifications off (or didn't allow them).
var ErrNotificationsOff = platform.ErrNotificationsOff

// PickedFile is a file the user picked (with package system/files) or
// another app shared (SharedContent), open for reading, with what's
// known about it.
type PickedFile struct {
	io.ReadCloser
	// Name is the display name ("Q3 report.pdf"), without a directory.
	Name string
	// MIME is the content type, from the name's extension or, failing
	// that, the first bytes of the content.
	MIME string
	// Size is the length in bytes, or -1 when unknown.
	Size int64
	// Path is the file's absolute path on desktops, for work that
	// needs the file itself rather than a stream (opening a disk image
	// at random offsets, reopening it later); on iOS, the path of the
	// picker's copy in the app's temporary directory. It's empty on
	// Android and the web, whose pickers give content without a path.
	Path string
}
