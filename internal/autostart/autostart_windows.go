//go:build windows

package autostart

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// legacyTaskName was the Task Scheduler task name used by versions prior to
// switching to a Startup-folder launcher. Task Scheduler task creation can
// be blocked by local policy for non-admin users, which defeated the
// no-elevation-required goal; Uninstall still removes a leftover legacy
// task (best-effort) so upgrading users don't end up with an orphaned one.
const legacyTaskName = "NetworkChecker"

const startupFileName = "NetworkChecker.cmd"

func startupFilePath() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", fmt.Errorf("APPDATA environment variable is not set")
	}
	return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", startupFileName), nil
}

// Install writes a launcher into the current user's Startup folder. Windows
// always allows a standard user to write there and always runs its contents
// at logon, so this needs no elevation in any environment.
func Install(exePath string) error {
	path, err := startupFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf("@echo off\r\nstart /min \"\" \"%s\"\r\n", exePath)
	return os.WriteFile(path, []byte(content), 0o644)
}

func Uninstall() error {
	path, err := startupFilePath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	_, _ = exec.Command("schtasks", "/delete", "/tn", legacyTaskName, "/f").CombinedOutput()
	return nil
}

func IsInstalled() (bool, error) {
	path, err := startupFilePath()
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
