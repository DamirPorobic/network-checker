//go:build darwin

package netinfo

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// lookupSSID shells out to `networksetup -getairportnetwork <iface>` and
// returns the current SSID. Returns "" if iface isn't a Wi-Fi interface or
// nothing is associated.
func lookupSSID(iface string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "networksetup", "-getairportnetwork", iface).Output()
	if err != nil {
		return ""
	}

	line := strings.TrimSpace(string(out))
	const prefix = "Current Wi-Fi Network: "
	if !strings.HasPrefix(line, prefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(line, prefix))
}
