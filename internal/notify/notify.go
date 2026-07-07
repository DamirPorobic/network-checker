// Package notify sends desktop notifications for connectivity events,
// respecting per-event config toggles.
package notify

import (
	"fmt"
	"time"

	"github.com/gen2brain/beeep"

	"github.com/damirporobic/network-checker/internal/config"
)

const appTitle = "Network Checker"

type Notifier struct {
	cfg config.NotifyConfig
}

func New(cfg config.NotifyConfig) *Notifier {
	return &Notifier{cfg: cfg}
}

func (n *Notifier) OutageStart(target, iface, ssid string) {
	if !n.cfg.OnOutageStart {
		return
	}
	_ = beeep.Notify(appTitle, fmt.Sprintf("Connection lost on %s%s — target %s unreachable", iface, ssidSuffix(ssid), target), "")
}

func (n *Notifier) OutageEnd(target, iface, ssid string, duration time.Duration) {
	if !n.cfg.OnOutageEnd {
		return
	}
	_ = beeep.Notify(appTitle, fmt.Sprintf("Connection restored on %s%s — outage lasted %s", iface, ssidSuffix(ssid), duration.Round(time.Second)), "")
}

func (n *Notifier) LatencyDegraded(target, iface, ssid string, latencyMs float64) {
	if !n.cfg.OnLatencyDegraded {
		return
	}
	_ = beeep.Notify(appTitle, fmt.Sprintf("Latency degraded on %s%s — %.0fms to %s", iface, ssidSuffix(ssid), latencyMs, target), "")
}

func (n *Notifier) LatencyRecovered(target, iface, ssid string, duration time.Duration, latencyMs float64) {
	if !n.cfg.OnLatencyRecovered {
		return
	}
	_ = beeep.Notify(appTitle, fmt.Sprintf("Latency recovered on %s%s — now %.0fms, was degraded for %s", iface, ssidSuffix(ssid), latencyMs, duration.Round(time.Second)), "")
}

func ssidSuffix(ssid string) string {
	if ssid == "" {
		return ""
	}
	return fmt.Sprintf(" (%s)", ssid)
}
