// Package autostart registers/unregisters network-checker with the current
// OS's native per-user startup mechanism (Windows Task Scheduler, systemd
// user units on Linux, launchd LaunchAgents on macOS). All operations are
// user-level and require no elevated privileges.
//
// Install, Uninstall, and IsInstalled are implemented per-OS in
// autostart_<os>.go, all with this same signature:
//
//	func Install(exePath string) error
//	func Uninstall() error
//	func IsInstalled() (bool, error)
package autostart
