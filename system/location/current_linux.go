//go:build linux && !android

package location

import (
	"context"
	"time"

	"gioui.org/app"
	"github.com/godbus/dbus/v5"
)

const bus = "org.freedesktop.GeoClue2"

func Current(ctx context.Context) (Position, error) {
	c, err := dbus.ConnectSystemBus()
	if err != nil {
		return Position{}, err
	}
	defer c.Close()
	var client dbus.ObjectPath
	if err = c.Object(bus, "/org/freedesktop/GeoClue2/Manager").CallWithContext(ctx, bus+".Manager.GetClient", 0).Store(&client); err != nil {
		return Position{}, err
	}
	obj := c.Object(bus, client)
	id := app.ID
	if id == "" {
		id = "giode"
	}
	if err = obj.SetProperty(bus+".Client.DesktopId", dbus.MakeVariant(id)); err != nil {
		return Position{}, err
	}
	if err = obj.SetProperty(bus+".Client.RequestedAccuracyLevel", dbus.MakeVariant(uint32(8))); err != nil {
		return Position{}, err
	}
	if err = obj.CallWithContext(ctx, bus+".Client.Start", 0).Err; err != nil {
		return Position{}, err
	}
	defer obj.Call(bus+".Client.Stop", dbus.FlagNoReplyExpected)
	for {
		var addr dbus.ObjectPath
		if err = obj.StoreProperty(bus+".Client.Location", &addr); err != nil {
			return Position{}, err
		}
		if addr != "" && addr != "/" {
			v := c.Object(bus, addr)
			p := Position{Time: time.Now()}
			for name, x := range map[string]*float64{"Latitude": &p.Latitude, "Longitude": &p.Longitude, "Accuracy": &p.Accuracy} {
				if err = v.StoreProperty(bus+".Location."+name, x); err != nil {
					return Position{}, err
				}
			}
			return p, nil
		}
		select {
		case <-ctx.Done():
			return Position{}, ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
}
