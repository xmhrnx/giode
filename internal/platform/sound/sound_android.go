//go:build android

package sound

import (
	"gioui.org/app"

	"github.com/xmhrnx/giode/v2/internal/mobile"
)

// playSound plays the samples, as 16-bit PCM, through an AudioTrack.
func playSound(_ []byte, w wavInfo) error {
	return mobile.PlaySound(app.JavaVM(), app.AppContext(), w.pcm16(), w.rate, w.channels)
}
