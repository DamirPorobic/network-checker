// Package netinfo identifies which local network interface (and, for Wi-Fi,
// which SSID) is currently used to reach a given target.
package netinfo

import (
	"net"
	"strconv"
)

type Connection struct {
	Interface string
	SSID      string
}

// Detect resolves the local interface that would be used to reach
// host:port (via a UDP "connect", which performs routing lookup without
// sending any packets) and, best-effort, the Wi-Fi SSID of that interface.
func Detect(host string, port int) Connection {
	iface := detectInterfaceName(host, port)
	conn := Connection{Interface: iface}
	if iface != "" {
		conn.SSID = lookupSSID(iface)
	}
	return conn
}

func detectInterfaceName(host string, port int) string {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	udpConn, err := net.Dial("udp", addr)
	if err != nil {
		return ""
	}
	defer udpConn.Close()

	localAddr, ok := udpConn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return ""
	}
	localIP := localAddr.IP

	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range ifaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			if ipNet.IP.Equal(localIP) {
				return iface.Name
			}
		}
	}
	return ""
}
