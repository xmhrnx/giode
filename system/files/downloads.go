package files

import (
	"context"
	"os"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform/shell"
)

// SaveToDownloads copies the file at path into the user's Downloads
// folder, under folder (the app's name when empty), and returns where
// it went. Use it for files the user receives or exports and expects
// to find with their other downloads.
//
//   - Android: Download/<folder> through MediaStore, where the Files and
//     Downloads apps show it; Android 10 or later, no permission. It
//     returns the content:// URI.
//   - iOS: the app's Documents/<folder>, which the Files app shows under
//     the app when Info.plist has UIFileSharingEnabled and
//     LSSupportsOpeningDocumentsInPlace (set both to true under
//     [ios.plist] in giode.toml). It returns the file's path.
//   - Desktops: the Downloads folder (Windows' known folder,
//     XDG_DOWNLOAD_DIR on Linux, ~/Downloads on macOS). It returns the
//     file's path.
//
// A file of the same name isn't overwritten: the copy gets " (2)" and
// so on. It copies the whole file.
func SaveToDownloads(ctx context.Context, a *app.App, path, folder string) (string, error) {
	if _, err := os.Stat(path); err != nil {
		return "", err
	}
	return shell.SaveToDownloads(ctx, path, apphost.MIMEType(path), folderName(a, folder))
}

// OpenDownloads shows where SaveToDownloads puts files: the Downloads
// app on Android, the app's folder in the Files app on iOS, and
// Downloads/<folder> in the file manager on desktops (folder is the
// app's name when empty).
func OpenDownloads(ctx context.Context, a *app.App, folder string) error {
	return shell.OpenDownloads(ctx, apphost.Of(a), folderName(a, folder))
}

// folderName is folder, else the app's name.
func folderName(a *app.App, folder string) string {
	return apphost.FolderName(apphost.Of(a), app.AppName, folder)
}
