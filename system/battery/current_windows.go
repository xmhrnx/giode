package battery

import (
	"context"
	"unsafe"

	"github.com/xmhrnx/giode/v2/internal/platform"
	"golang.org/x/sys/windows"
)

func Current(ctx context.Context) (Status, error) {
	var data struct {
		AC, Flag, Percent, Saver byte
		Remaining, Full          uint32
	}
	ok, _, err := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetSystemPowerStatus").Call(uintptr(unsafe.Pointer(&data)))
	if ok == 0 {
		return Status{}, err
	}
	if data.Percent > 100 {
		return Status{}, platform.ErrNotSupported
	}
	return Status{float64(data.Percent) / 100, data.Flag&8 != 0 || data.AC == 1 && data.Percent == 100, data.Saver != 0, true}, nil
}
