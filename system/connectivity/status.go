//go:build !js

package connectivity

import (
	"net"
	"strings"
)

func Current() Status {
	list, _ := net.Interfaces()
	for _, n := range list {
		if n.Flags&net.FlagUp == 0 || n.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := n.Addrs()
		for _, a := range addrs {
			ip, _, err := net.ParseCIDR(a.String())
			if err != nil || !ip.IsGlobalUnicast() {
				continue
			}
			name := strings.ToLower(n.Name)
			kind := "unknown"
			switch {
			case strings.HasPrefix(name, "wl") || strings.Contains(name, "wi-fi"):
				kind = "wifi"
			case strings.HasPrefix(name, "eth") || strings.HasPrefix(name, "enp"):
				kind = "ethernet"
			case strings.HasPrefix(name, "rmnet") || strings.HasPrefix(name, "pdp_ip"):
				kind = "cellular"
			}
			return Status{Online: true, Type: kind}
		}
	}
	return Status{Type: "none"}
}
