package contacts

import (
	"context"
	"encoding/json"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/browser"
)

func Pick(ctx context.Context, a *app.App) ([]Contact, error) {
	if !browser.Has(js.Global().Get("navigator").Get("contacts"), "select") {
		return pickFile(ctx, a)
	}
	data, err := browser.Await(ctx, "contactPicker")
	if err != nil {
		return nil, err
	}
	var results []Contact
	err = json.Unmarshal([]byte(data.String()), &results)
	return results, err
}
