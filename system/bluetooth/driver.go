//go:build (linux && !android) || windows || (darwin && cgo && !ios) || (js && wasm)

package bluetooth

import (
	"context"
	"errors"
	"sync"

	ble "tinygo.org/x/bluetooth"
)

var scanning sync.Mutex
var enable = sync.OnceValue(func() error { return ble.DefaultAdapter.Enable() })

func scan(ctx context.Context, services []string, visit func(Device) bool) error {
	if !scanning.TryLock() {
		return errBusy
	}
	defer scanning.Unlock()
	if err := enable(); err != nil {
		return err
	}
	ids := make([]ble.UUID, len(services))
	for i, s := range services {
		v, err := ble.ParseUUID(s)
		if err != nil {
			return err
		}
		ids[i] = v
	}
	a := ble.DefaultAdapter
	requested(a, ids)
	stop := context.AfterFunc(ctx, func() { a.StopScan() })
	defer stop()
	err := a.Scan(func(adapter *ble.Adapter, r ble.ScanResult) {
		d := Device{Name: r.LocalName(), Address: r.Address.String(), RSSI: int(r.RSSI), connect: func() (Connection, error) {
			device, err := adapter.Connect(r.Address, ble.ConnectionParams{})
			if err != nil {
				return nil, err
			}
			return connection{device}, nil
		}}
		if ctx.Err() != nil || !visit(d) {
			adapter.StopScan()
		}
	})
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

type connection struct{ device ble.Device }

func (c connection) Close() error { return c.device.Disconnect() }
func (c connection) Characteristic(service, id string) (Characteristic, error) {
	sid, err := ble.ParseUUID(service)
	if err != nil {
		return nil, err
	}
	cid, err := ble.ParseUUID(id)
	if err != nil {
		return nil, err
	}
	services, err := c.device.DiscoverServices([]ble.UUID{sid})
	if err != nil {
		return nil, err
	}
	if len(services) == 0 {
		return nil, errors.New("bluetooth: service not found")
	}
	chars, err := services[0].DiscoverCharacteristics([]ble.UUID{cid})
	if err != nil {
		return nil, err
	}
	if len(chars) == 0 {
		return nil, errors.New("bluetooth: characteristic not found")
	}
	return &chars[0], nil
}
