// Package open hands links, files and folders to the apps that open
// them: the browser, the mail or phone app, the file's default app, the
// file manager.
package open

import (
	"context"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform/shell"
)

// URL opens rawURL in the app that handles it - the browser for web
// links, the mail or phone app for mailto: and tel: - on every
// platform: an ACTION_VIEW intent on Android, UIApplication openURL on
// iOS, and open, xdg-open or the URL handler on desktops. Only http,
// https, mailto, tel and sms links are opened; others return an error,
// so links from untrusted content can't reach local files or scripts.
//
// Links in RichText and Markdown open the same way unless the paragraph
// has its own OnLink handler.
func URL(ctx context.Context, a *app.App, rawURL string) error {
	u, err := shell.CheckURL(rawURL)
	if err != nil {
		return err
	}
	return shell.OpenURL(ctx, apphost.Of(a), u)
}

// With opens the file at path in another app, the one the system picks
// for its type, as tapping or double-clicking it in a file manager
// would - rather than through sharing:
//
//   - Android: an ACTION_VIEW intent with the file's type (guessed from
//     its extension), opening the user's default app or the system's
//     choice of apps. The file is handed over read-only through the
//     app's content provider, which giode build declares; an app built
//     by an older giode hands over a copy in Downloads instead (Android
//     10 or later). With no app for the type, it returns an error.
//   - iOS: the "Open in…" menu of the apps that open the file, or, when
//     none does, a Quick Look preview with the share button.
//   - Desktops: the file's default app (ShellExecute on Windows, which
//     asks with "Open with" when the type has none; NSWorkspace on
//     macOS; on Linux the desktop portal's OpenURI, which Flatpak and
//     Snap apps need, else xdg-open). It waits for the portal's answer:
//     giode.ErrCanceled when the user dismisses its app chooser.
//   - Browsers open supported media, PDF and text files in a new tab.
//
// Call it from a goroutine: on Android it may copy the file.
func With(ctx context.Context, a *app.App, path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return err
	}
	if st.IsDir() {
		return &os.PathError{Op: "open with", Path: abs, Err: os.ErrInvalid}
	}
	return shell.OpenWith(ctx, apphost.Of(a), abs, apphost.MIMEType(abs))
}

// Folder opens the folder at path in the file manager: Explorer,
// Finder or the desktop's file manager; on iOS the Files app, for
// folders inside the app's Documents. Android returns
// giode.ErrNotSupported: use files.OpenDownloads. To select an item inside its
// folder on desktops, use Reveal.
func Folder(ctx context.Context, a *app.App, path string) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !st.IsDir() {
		return &os.PathError{Op: "open folder", Path: path, Err: os.ErrInvalid}
	}
	return shell.OpenFolder(ctx, apphost.Of(a), path)
}

// Reveal selects path in Explorer, Finder or a desktop file manager.
// On Linux and BSD it opens the containing folder if the file manager
// cannot select items. Mobile and web return giode.ErrNotSupported.
// It never opens the file or a share dialog.
func Reveal(ctx context.Context, _ *app.App, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if path == "" {
		return &os.PathError{Op: "reveal", Path: path, Err: os.ErrInvalid}
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if _, err := os.Stat(abs); err != nil {
		return err
	}
	return shell.Reveal(abs)
}
