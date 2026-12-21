//go:build (linux && !android) || windows || (darwin && cgo && !ios)

package bluetooth

import ble "tinygo.org/x/bluetooth"

func requested(*ble.Adapter, []ble.UUID) {}
