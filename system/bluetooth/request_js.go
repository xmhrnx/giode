package bluetooth

import ble "tinygo.org/x/bluetooth"

func requested(a *ble.Adapter, ids []ble.UUID) { a.RequestedServices = ids }
