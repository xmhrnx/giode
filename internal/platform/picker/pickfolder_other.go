//go:build android || ios || (!linux && !darwin && !windows && !js)

package picker

import "github.com/xmhrnx/giode/v2/internal/platform"

// PickFolder: phones give apps no plain paths to folders.
func PickFolder(h platform.Host, title, dir string) (string, error) {
	return "", platform.ErrNotSupported
}
