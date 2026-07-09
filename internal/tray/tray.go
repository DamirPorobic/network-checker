// Package tray shows a system tray icon reflecting live connectivity
// status, with menu actions to pause/resume monitoring and quit. It is only
// implemented on Windows for now; Supported reports false elsewhere so
// callers can fall back to running headless.
package tray

// Status is polled periodically to refresh the tray icon and tooltip.
type Status struct {
	Running   bool
	Connected bool
	LatencyMs float64
	Target    string
	LogDir    string
	LogFile   string
}
