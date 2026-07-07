// Package outlog writes structured, rotating log entries for outage and
// latency-degradation events.
package outlog

import (
	"log/slog"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger struct {
	logger *slog.Logger
	file   *lumberjack.Logger
}

// New opens (creating if needed) a rotating log file at path. maxSizeMb and
// maxFiles map directly to lumberjack's MaxSize and MaxBackups.
func New(path string, maxSizeMb, maxFiles int) *Logger {
	file := &lumberjack.Logger{
		Filename:   path,
		MaxSize:    maxSizeMb,
		MaxBackups: maxFiles,
	}
	handler := slog.NewTextHandler(file, &slog.HandlerOptions{Level: slog.LevelInfo})
	return &Logger{logger: slog.New(handler), file: file}
}

func (l *Logger) Close() error {
	return l.file.Close()
}

func (l *Logger) OutageStart(target, iface, ssid string) {
	l.logger.Warn("connectivity outage started",
		"event", "OUTAGE_START", "target", target, "interface", iface, "ssid", ssid)
}

func (l *Logger) OutageEnd(target, iface, ssid string, duration time.Duration) {
	l.logger.Info("connectivity restored",
		"event", "OUTAGE_END", "target", target, "interface", iface, "ssid", ssid,
		"duration", duration.String())
}

func (l *Logger) LatencyDegraded(target, iface, ssid string, latencyMs float64) {
	l.logger.Warn("latency degraded",
		"event", "LATENCY_DEGRADED", "target", target, "interface", iface, "ssid", ssid,
		"latency_ms", latencyMs)
}

func (l *Logger) LatencyRecovered(target, iface, ssid string, duration time.Duration, latencyMs float64) {
	l.logger.Info("latency recovered",
		"event", "LATENCY_RECOVERED", "target", target, "interface", iface, "ssid", ssid,
		"duration", duration.String(), "latency_ms", latencyMs)
}
