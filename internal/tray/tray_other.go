//go:build !windows

package tray

func Supported() bool { return false }

// Run is never called when Supported reports false.
func Run(statusFn func() Status, setRunning func(bool), quit func()) {}
