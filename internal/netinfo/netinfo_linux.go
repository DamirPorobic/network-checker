//go:build linux

package netinfo

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// lookupSSID shells out to `nmcli` and returns the SSID currently active on
// iface. Returns "" if nmcli is unavailable, iface isn't Wi-Fi, or nothing
// is associated.
func lookupSSID(iface string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "nmcli", "-t", "-f", "DEVICE,ACTIVE,SSID", "dev", "wifi").Output()
	if err != nil {
		return ""
	}

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, ":", 3)
		if len(fields) != 3 {
			continue
		}
		device, active, ssid := fields[0], fields[1], fields[2]
		if device == iface && active == "yes" {
			return ssid
		}
	}
	return ""
}
