//go:build !android

package session

import (
	"fmt"
	"os"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

const playerIF = "org.mpris.MediaPlayer2.Player"
const rootIF = "org.mpris.MediaPlayer2"
const path = "/org/mpris/MediaPlayer2"

type player struct {
	conn  *dbus.Conn
	props *prop.Properties
}

func Open(m Metadata, fn func(Action)) (Session, error) {
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	fail := func(err error) (Session, error) { c.Close(); return nil, err }
	name := fmt.Sprintf("org.mpris.MediaPlayer2.giode.instance%d", os.Getpid())
	reply, err := c.RequestName(name, dbus.NameFlagDoNotQueue)
	if err != nil {
		return fail(err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		return fail(fmt.Errorf("media session already open"))
	}
	dispatch := func(action Action) func() *dbus.Error {
		return func() *dbus.Error {
			if fn != nil {
				go fn(action)
			}
			return nil
		}
	}
	if err = c.ExportMethodTable(map[string]any{"Play": dispatch(Play), "Pause": dispatch(Pause), "Next": dispatch(Next), "Previous": dispatch(Previous), "Stop": dispatch(Stop), "PlayPause": dispatch(Toggle)}, path, playerIF); err != nil {
		return fail(err)
	}
	value := func(v any) *prop.Prop { return &prop.Prop{Value: v, Emit: prop.EmitTrue} }
	props, err := prop.Export(c, path, prop.Map{
		rootIF:   {"Identity": value("Giode"), "CanRaise": value(false), "CanQuit": value(false), "HasTrackList": value(false), "SupportedUriSchemes": value([]string{}), "SupportedMimeTypes": value([]string{})},
		playerIF: {"CanControl": value(true), "CanSeek": value(false), "CanPlay": value(true), "CanPause": value(true), "CanGoNext": value(true), "CanGoPrevious": value(true), "Metadata": value(map[string]dbus.Variant{}), "PlaybackStatus": value("Stopped"), "Rate": value(1.0), "Position": value(int64(0)), "Volume": value(1.0), "MinimumRate": value(1.0), "MaximumRate": value(1.0)},
	})
	if err != nil {
		return fail(err)
	}
	p := &player{c, props}
	return p, p.Update(m)
}
func (p *player) Close() error { return p.conn.Close() }
func (p *player) Update(m Metadata) error {
	status := "Paused"
	if m.Playing {
		status = "Playing"
	}
	v := dbus.MakeVariant
	p.props.SetMust(playerIF, "Metadata", map[string]dbus.Variant{"mpris:trackid": v(dbus.ObjectPath("/org/giode/track")), "xesam:title": v(m.Title), "xesam:artist": v([]string{m.Artist}), "xesam:album": v(m.Album), "mpris:artUrl": v(m.Artwork)})
	p.props.SetMust(playerIF, "PlaybackStatus", status)
	return nil
}
