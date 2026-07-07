//go:build windows

package netinfo

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// lookupSSID shells out to `netsh wlan show interfaces` and returns the SSID
// for the block whose Name matches iface. Returns "" for non-Wi-Fi
// interfaces or if netsh output can't be parsed.
func lookupSSID(iface string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "netsh", "wlan", "show", "interfaces").Output()
	if err != nil {
		return ""
	}

	var currentName, currentSSID string
	flush := func() string {
		if strings.EqualFold(currentName, iface) {
			return currentSSID
		}
		return ""
	}

	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if result := flush(); result != "" {
				return result
			}
			currentName, currentSSID = "", ""
			continue
		}
		key, value, ok := splitKeyValue(trimmed)
		if !ok {
			continue
		}
		switch key {
		case "Name":
			currentName = value
		case "SSID":
			currentSSID = value
		}
	}
	return flush()
}

// splitKeyValue splits a "Key    : Value" netsh output line, matching the
// key exactly so "SSID" isn't confused with "BSSID".
func splitKeyValue(line string) (key, value string, ok bool) {
	idx := strings.Index(line, ":")
	if idx < 0 {
		return "", "", false
	}
	key = strings.TrimSpace(line[:idx])
	value = strings.TrimSpace(line[idx+1:])
	return key, value, true
}
