//go:build !windows && !(darwin && !ios) && !(linux && !android && !nox11)

package window

import "github.com/xmhrnx/giode/v2/internal/platform"

// ApplyFrame does nothing here: the platform has no native frame to
// style, or no API for it.
func ApplyFrame(h platform.Host, f FrameStyle, systemDark bool) {}

// FrameNeedsRefresh is macOS's.
const FrameNeedsRefresh = false
