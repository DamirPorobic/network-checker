// Package monitor implements the outage/latency-degradation state machine:
// it probes on a fixed interval and fires events only on state transitions.
package monitor

import (
	"context"
	"time"

	"github.com/damirporobic/network-checker/internal/config"
)

// EventSink receives outage/latency transition events. Both the outage
// logger and the desktop notifier implement this interface.
type EventSink interface {
	OutageStart(target, iface, ssid string)
	OutageEnd(target, iface, ssid string, duration time.Duration)
	LatencyDegraded(target, iface, ssid string, latencyMs float64)
	LatencyRecovered(target, iface, ssid string, duration time.Duration, latencyMs float64)
}

// ProbeFunc performs one connectivity probe.
type ProbeFunc func() (ok bool, latencyMs float64)

// NetInfoFunc returns the currently active interface name and SSID.
type NetInfoFunc func() (iface, ssid string)

// Clock abstracts time.Now for testability.
type Clock func() time.Time

type Monitor struct {
	cfg     config.Config
	target  string
	probe   ProbeFunc
	netinfo NetInfoFunc
	sinks   []EventSink
	now     Clock

	consecutiveFail int
	consecutiveHigh int
	inOutage        bool
	outageStart     time.Time
	inDegraded      bool
	degradedStart   time.Time
}

func New(cfg config.Config, target string, probe ProbeFunc, netinfo NetInfoFunc, sinks []EventSink) *Monitor {
	return &Monitor{
		cfg:     cfg,
		target:  target,
		probe:   probe,
		netinfo: netinfo,
		sinks:   sinks,
		now:     time.Now,
	}
}

// Run blocks, calling Tick on the configured interval until ctx is done.
func (m *Monitor) Run(ctx context.Context) {
	interval := time.Duration(m.cfg.CheckIntervalSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	m.Tick()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.Tick()
		}
	}
}

// Tick runs a single probe cycle and updates state, firing sink events on
// any transitions. Exported so tests can drive it without a real ticker.
func (m *Monitor) Tick() {
	ok, latencyMs := m.probe()
	iface, ssid := m.netinfo()

	if m.cfg.Checks.Loss {
		m.tickLoss(ok, iface, ssid)
	}
	if m.cfg.Checks.Latency && ok {
		m.tickLatency(latencyMs, iface, ssid)
	}
}

func (m *Monitor) tickLoss(ok bool, iface, ssid string) {
	if !ok {
		m.consecutiveFail++
		if !m.inOutage && m.consecutiveFail >= m.cfg.Loss.ConsecutiveFailuresForOutage {
			m.inOutage = true
			m.outageStart = m.now()
			for _, s := range m.sinks {
				s.OutageStart(m.target, iface, ssid)
			}
		}
		return
	}

	m.consecutiveFail = 0
	if m.inOutage {
		m.inOutage = false
		duration := m.now().Sub(m.outageStart)
		for _, s := range m.sinks {
			s.OutageEnd(m.target, iface, ssid, duration)
		}
	}
}

func (m *Monitor) tickLatency(latencyMs float64, iface, ssid string) {
	if latencyMs > m.cfg.Latency.ThresholdMs {
		m.consecutiveHigh++
		if !m.inDegraded && m.consecutiveHigh >= m.cfg.Latency.ConsecutiveHighForDegraded {
			m.inDegraded = true
			m.degradedStart = m.now()
			for _, s := range m.sinks {
				s.LatencyDegraded(m.target, iface, ssid, latencyMs)
			}
		}
		return
	}

	m.consecutiveHigh = 0
	if m.inDegraded {
		m.inDegraded = false
		duration := m.now().Sub(m.degradedStart)
		for _, s := range m.sinks {
			s.LatencyRecovered(m.target, iface, ssid, duration, latencyMs)
		}
	}
}
