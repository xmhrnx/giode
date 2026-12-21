package clipimage

import (
	"context"
	"image"

	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/platform"
)

func Read(ctx context.Context, h platform.Host) (image.Image, error) {
	data, err := browser.Await(ctx, "clipboardImage", maxImage)
	if err != nil || !data.Truthy() {
		return nil, err
	}
	return decode(browser.Copy(data))
}
