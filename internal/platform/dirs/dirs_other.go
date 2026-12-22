//go:build android || js

package dirs

import "github.com/xmhrnx/giode/v2/internal/platform"

// Android's folders are MediaStore collections, reached through Java;
// the web uses downloads without exposing a directory.

func Pictures() (string, error)  { return "", platform.ErrNotSupported }
func Downloads() (string, error) { return "", platform.ErrNotSupported }

func Documents() (string, error) { return "", platform.ErrNotSupported }
