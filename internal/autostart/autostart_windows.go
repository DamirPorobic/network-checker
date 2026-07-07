//go:build windows

package autostart

import (
	"fmt"
	"os/exec"
)

const taskName = "NetworkChecker"

// Install registers a Task Scheduler task that runs exePath at user logon.
// Uses /rl limited so no admin elevation prompt is required.
func Install(exePath string) error {
	cmd := exec.Command("schtasks", "/create",
		"/tn", taskName,
		"/tr", fmt.Sprintf("\"%s\"", exePath),
		"/sc", "onlogon",
		"/rl", "limited",
		"/f",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks create failed: %w: %s", err, out)
	}
	return nil
}

func Uninstall() error {
	cmd := exec.Command("schtasks", "/delete", "/tn", taskName, "/f")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks delete failed: %w: %s", err, out)
	}
	return nil
}

func IsInstalled() (bool, error) {
	cmd := exec.Command("schtasks", "/query", "/tn", taskName)
	if err := cmd.Run(); err != nil {
		// schtasks exits non-zero when the task doesn't exist.
		return false, nil
	}
	return true, nil
}
