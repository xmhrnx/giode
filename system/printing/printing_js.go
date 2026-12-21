package printing

import (
	"context"
	"syscall/js"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/browser"
)

var supported = browser.Has(js.Global(), "print")

func printFile(ctx context.Context, _ *giode.App, path string, opts Options) error {
	_, err := browser.Await(ctx, "print", path, apphost.MIMEType(path), opts.JobName)
	return err
}
