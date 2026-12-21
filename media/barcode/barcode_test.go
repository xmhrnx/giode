package barcode

import (
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func TestQR(t *testing.T) {
	im, err := qrcode.NewQRCodeWriter().Encode("hello", gozxing.BarcodeFormat_QR_CODE, 144, 144, nil)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := Decode(im); err != nil || v.Text != "hello" {
		t.Fatal(v, err)
	}
}
