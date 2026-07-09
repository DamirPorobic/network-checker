// Package monitor implements the outage/latency-degradation state machine:
// it probes on a fixed interval and fires events only on state transitions.
package monitor

import (
	"context"
	"sync"
	"sync/atomic"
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

// Result is the outcome of the most recent probe, exposed for callers (e.g.
// a tray icon) that want to display live status without participating in
// the outage/latency state machine.
type Result struct {
	OK        bool
	LatencyMs float64
	Iface     string
	SSID      string
	At        time.Time
}

type Monitor struct {
	cfg     config.Config
	target  string
	probe   ProbeFunc
	netinfo NetInfoFunc
	sinks   []EventSink
	now     Clock

	paused atomic.Bool

	resultMu sync.Mutex
	result   Result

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
// While Paused, ticks are skipped (no probing, no state changes) but Run
// keeps running so it resumes on the same schedule once Resume is called.
func (m *Monitor) Run(ctx context.Context) {
	interval := time.Duration(m.cfg.CheckIntervalSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	m.tickUnlessPaused()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.tickUnlessPaused()
		}
	}
}

// Pause stops Run from ticking until Resume is called. It doesn't affect
// direct Tick() calls.
func (m *Monitor) Pause() { m.paused.Store(true) }

// Resume undoes Pause.
func (m *Monitor) Resume() { m.paused.Store(false) }

// Paused reports whether Run is currently skipping ticks.
func (m *Monitor) Paused() bool { return m.paused.Load() }

// LastResult returns the outcome of the most recent probe, or the zero
// Result if Tick hasn't run yet.
func (m *Monitor) LastResult() Result {
	m.resultMu.Lock()
	defer m.resultMu.Unlock()
	return m.result
}

func (m *Monitor) tickUnlessPaused() {
	if m.paused.Load() {
		return
	}
	m.Tick()
}

// Tick runs a single probe cycle and updates state, firing sink events on
// any transitions. Exported so tests can drive it without a real ticker.
func (m *Monitor) Tick() {
	ok, latencyMs := m.probe()
	iface, ssid := m.netinfo()

	m.resultMu.Lock()
	m.result = Result{OK: ok, LatencyMs: latencyMs, Iface: iface, SSID: ssid, At: m.now()}
	m.resultMu.Unlock()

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
