// Package barcode decodes camera frames and still images locally.
package barcode

import (
	"errors"
	"image"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/aztec"
	"github.com/makiuchi-d/gozxing/datamatrix"
	"github.com/makiuchi-d/gozxing/oned"
	"github.com/makiuchi-d/gozxing/qrcode"
)

type Result struct{ Text, Format string }

var ErrNotFound = errors.New("barcode: no readable code")

func Decode(im image.Image) (Result, error) {
	if im == nil || im.Bounds().Empty() {
		return Result{}, ErrNotFound
	}
	bmp, err := gozxing.NewBinaryBitmapFromImage(im)
	if err != nil {
		return Result{}, err
	}
	readers := []gozxing.Reader{qrcode.NewQRCodeReader(), datamatrix.NewDataMatrixReader(), aztec.NewAztecReader(), oned.NewMultiFormatUPCEANReader(nil), oned.NewCode128Reader(), oned.NewCode39Reader(), oned.NewCode93Reader(), oned.NewITFReader(), oned.NewCodaBarReader()}
	for _, r := range readers {
		if v, err := r.DecodeWithoutHints(bmp); err == nil {
			return Result{v.GetText(), v.GetBarcodeFormat().String()}, nil
		}
	}
	return Result{}, ErrNotFound
}
