package ocr

import (
	"context"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/browser"
)

var supported = browser.Has(js.Global(), "TextDetector")

func recognize(ctx context.Context, b []byte, _ Options) ([]byte, error) {
	v, err := browser.Await(ctx, "ocr", browser.Bytes(b))
	if err != nil {
		return nil, err
	}
	return []byte(v.String()), nil
}
