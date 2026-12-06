package app

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/platform/shell"
)

// openURL opens an http, https, mailto, tel or sms link in the app that
// handles it, as package system/open's URL does.
func (a *App) openURL(ctx context.Context, rawURL string) error {
	u, err := shell.CheckURL(rawURL)
	if err != nil {
		return err
	}
	return shell.OpenURL(ctx, a.host(), u)
}

// openLink is the default handler for RichText links.
func (a *App) openLink(u string) {
	go func() {
		if err := a.openURL(context.Background(), u); err != nil {
			a.logf(LogLevelWarning, "giode: opening link: %v", err)
		}
	}()
}
