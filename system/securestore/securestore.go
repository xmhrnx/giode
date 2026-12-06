// Package securestore keeps small secrets - API keys, tokens - in the
// platform's credential store rather than a file: the Keychain on iOS
// and macOS (accessible after first unlock, this device only, on iOS),
// the Android Keystore (values encrypted with a key that never leaves
// the device), the Secret Service (GNOME Keyring, KWallet) on Linux,
// and DPAPI-encrypted files on Windows. Values copied off the device,
// such as in a backup, can't be read elsewhere.
//
// Its functions may be called from any goroutine, but can block (a
// Linux keyring may prompt to unlock), so keep them off the UI
// goroutine. Sign-in sessions (package services/auth) keep their tokens
// here too.
package securestore

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2/internal/platform"
	"github.com/xmhrnx/giode/v2/internal/platform/securestore"
)

// ErrNotFound is returned by Get for a name with no value.
var ErrNotFound = platform.ErrNotFound

// Service names the app in the credential store, keeping its entries
// apart from other apps'. It defaults to the executable's name; set it
// before first use to something stable, such as a reverse-DNS app ID.
var Service string

func service() string {
	if Service != "" {
		return Service
	}
	exe, err := os.Executable()
	if err != nil {
		return "giode"
	}
	return strings.TrimSuffix(filepath.Base(exe), filepath.Ext(exe))
}

// Set stores value under name, replacing any previous value.
func Set(name string, value []byte) error {
	return securestore.Set(service(), name, value)
}

// Get returns the value stored under name, or ErrNotFound.
func Get(name string) ([]byte, error) {
	return securestore.Get(service(), name)
}

// Delete removes the value stored under name; deleting a missing name
// is not an error.
func Delete(name string) error {
	return securestore.Delete(service(), name)
}
