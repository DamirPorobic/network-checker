package monitor

import (
	"reflect"
	"testing"
	"time"

	"github.com/damirporobic/network-checker/internal/config"
)

type recordedEvent struct {
	kind      string
	target    string
	iface     string
	ssid      string
	duration  time.Duration
	latencyMs float64
}

type fakeSink struct {
	events []recordedEvent
}

func (f *fakeSink) OutageStart(target, iface, ssid string) {
	f.events = append(f.events, recordedEvent{kind: "OUTAGE_START", target: target, iface: iface, ssid: ssid})
}

func (f *fakeSink) OutageEnd(target, iface, ssid string, duration time.Duration) {
	f.events = append(f.events, recordedEvent{kind: "OUTAGE_END", target: target, iface: iface, ssid: ssid, duration: duration})
}

func (f *fakeSink) LatencyDegraded(target, iface, ssid string, latencyMs float64) {
	f.events = append(f.events, recordedEvent{kind: "LATENCY_DEGRADED", target: target, iface: iface, ssid: ssid, latencyMs: latencyMs})
}

func (f *fakeSink) LatencyRecovered(target, iface, ssid string, duration time.Duration, latencyMs float64) {
	f.events = append(f.events, recordedEvent{kind: "LATENCY_RECOVERED", target: target, iface: iface, ssid: ssid, duration: duration, latencyMs: latencyMs})
}

func eventKinds(events []recordedEvent) []string {
	kinds := make([]string, len(events))
	for i, e := range events {
		kinds[i] = e.kind
	}
	return kinds
}

func scriptedProbe(results []bool, latencyMs float64) ProbeFunc {
	i := 0
	return func() (bool, float64) {
		ok := results[i]
		i++
		return ok, latencyMs
	}
}

func fakeClock() Clock {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return func() time.Time {
		now := t
		t = t.Add(time.Second)
		return now
	}
}

func staticNetInfo(iface, ssid string) NetInfoFunc {
	return func() (string, string) { return iface, ssid }
}

func TestTickLoss_OutageStartAndEnd(t *testing.T) {
	cfg := config.Default()
	cfg.Checks = config.ChecksConfig{Loss: true, Latency: false}
	cfg.Loss.ConsecutiveFailuresForOutage = 3

	// 2 healthy checks, 4 failures (crossing the threshold of 3), then recovery.
	results := []bool{true, false, false, false, false, true}
	sink := &fakeSink{}
	m := New(cfg, "1.1.1.1:443", scriptedProbe(results, 10), staticNetInfo("Wi-Fi", "HomeNet"), []EventSink{sink})
	m.now = fakeClock()

	for range results {
		m.Tick()
	}

	got := eventKinds(sink.events)
	want := []string{"OUTAGE_START", "OUTAGE_END"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
	if sink.events[0].iface != "Wi-Fi" || sink.events[0].ssid != "HomeNet" {
		t.Errorf("OUTAGE_START missing interface/ssid: %+v", sink.events[0])
	}
}

func TestTickLoss_BelowThresholdNeverFires(t *testing.T) {
	cfg := config.Default()
	cfg.Checks = config.ChecksConfig{Loss: true, Latency: false}
	cfg.Loss.ConsecutiveFailuresForOutage = 3

	// Only 2 consecutive failures, never reaches the threshold of 3.
	results := []bool{true, false, false, true}
	sink := &fakeSink{}
	m := New(cfg, "1.1.1.1:443", scriptedProbe(results, 10), staticNetInfo("eth0", ""), []EventSink{sink})
	m.now = fakeClock()

	for range results {
		m.Tick()
	}

	if len(sink.events) != 0 {
		t.Fatalf("expected no events, got %v", eventKinds(sink.events))
	}
}

func TestTickLatency_DegradedAndRecovered(t *testing.T) {
	cfg := config.Default()
	cfg.Checks = config.ChecksConfig{Loss: false, Latency: true}
	cfg.Latency.ThresholdMs = 100
	cfg.Latency.ConsecutiveHighForDegraded = 2

	sink := &fakeSink{}
	latencies := []float64{50, 150, 200, 40}
	i := 0
	probe := func() (bool, float64) {
		lat := latencies[i]
		i++
		return true, lat
	}
	m := New(cfg, "1.1.1.1:443", probe, staticNetInfo("Wi-Fi", "OfficeNet"), []EventSink{sink})
	m.now = fakeClock()

	for range latencies {
		m.Tick()
	}

	got := eventKinds(sink.events)
	want := []string{"LATENCY_DEGRADED", "LATENCY_RECOVERED"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestTick_LatencyIgnoredWhenCheckDisabled(t *testing.T) {
	cfg := config.Default()
	cfg.Checks = config.ChecksConfig{Loss: true, Latency: false}
	cfg.Loss.ConsecutiveFailuresForOutage = 10 // never triggers

	sink := &fakeSink{}
	// Latency values would trigger degradation if the check were enabled.
	m := New(cfg, "1.1.1.1:443", scriptedProbe([]bool{true, true, true}, 9999), staticNetInfo("eth0", ""), []EventSink{sink})
	m.now = fakeClock()

	for i := 0; i < 3; i++ {
		m.Tick()
	}

	if len(sink.events) != 0 {
		t.Fatalf("expected no latency events since checks.latency is disabled, got %v", eventKinds(sink.events))
	}
}

func TestTick_FailureDoesNotDoubleCountAsLatency(t *testing.T) {
	cfg := config.Default()
	cfg.Checks = config.ChecksConfig{Loss: true, Latency: true}
	cfg.Loss.ConsecutiveFailuresForOutage = 10 // never triggers
	cfg.Latency.ConsecutiveHighForDegraded = 1
	cfg.Latency.ThresholdMs = 100

	sink := &fakeSink{}
	probe := func() (bool, float64) { return false, 0 } // a failed probe reports 0 latency
	m := New(cfg, "1.1.1.1:443", probe, staticNetInfo("eth0", ""), []EventSink{sink})
	m.now = fakeClock()

	for i := 0; i < 3; i++ {
		m.Tick()
	}

	if len(sink.events) != 0 {
		t.Fatalf("expected no latency events on failed probes, got %v", eventKinds(sink.events))
	}
}

func TestPause_SkipsTicksUntilResumed(t *testing.T) {
	cfg := config.Default()
	cfg.Checks = config.ChecksConfig{Loss: true, Latency: false}

	probeCalls := 0
	probe := func() (bool, float64) {
		probeCalls++
		return true, 10
	}
	m := New(cfg, "1.1.1.1:443", probe, staticNetInfo("eth0", ""), nil)
	m.now = fakeClock()

	m.Pause()
	if !m.Paused() {
		t.Fatal("expected Paused() to be true after Pause()")
	}
	m.tickUnlessPaused()
	m.tickUnlessPaused()
	if probeCalls != 0 {
		t.Fatalf("expected probe not to be called while paused, got %d calls", probeCalls)
	}

	m.Resume()
	if m.Paused() {
		t.Fatal("expected Paused() to be false after Resume()")
	}
	m.tickUnlessPaused()
	if probeCalls != 1 {
		t.Fatalf("expected probe to be called once after resuming, got %d calls", probeCalls)
	}
}

func TestLastResult_ReflectsMostRecentTick(t *testing.T) {
	cfg := config.Default()
	cfg.Checks = config.ChecksConfig{Loss: true, Latency: true}

	probe := func() (bool, float64) { return true, 42 }
	m := New(cfg, "1.1.1.1:443", probe, staticNetInfo("Wi-Fi", "HomeNet"), nil)
	m.now = fakeClock()

	if zero := m.LastResult(); zero.At != (time.Time{}) {
		t.Fatalf("expected zero Result before any Tick, got %+v", zero)
	}

	m.Tick()

	got := m.LastResult()
	want := Result{OK: true, LatencyMs: 42, Iface: "Wi-Fi", SSID: "HomeNet", At: got.At}
	if got != want {
		t.Fatalf("LastResult() = %+v, want %+v", got, want)
	}
}
