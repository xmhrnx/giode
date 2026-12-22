// Package bluetooth discovers BLE peripherals and opens GATT characteristics.
package bluetooth

import (
	"context"
	"errors"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

type Device struct {
	Name, Address string
	RSSI          int
	connect       func() (Connection, error)
}

func (d Device) Connect() (Connection, error) {
	if d.connect == nil {
		return nil, platform.ErrNotSupported
	}
	return d.connect()
}

type Connection interface {
	Characteristic(service, characteristic string) (Characteristic, error)
	Close() error
}
type Characteristic interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	EnableNotifications(func([]byte)) error
}

var errBusy = errors.New("bluetooth: discovery already running")

// Scan stops on cancellation or when visit returns false. On web it opens
// a one-device picker. Declare requested services as canonical UUID strings.
func Scan(ctx context.Context, services []string, visit func(Device) bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if visit == nil {
		return errors.New("bluetooth: missing visitor")
	}
	return scan(ctx, services, visit)
}
