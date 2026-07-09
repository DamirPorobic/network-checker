//go:build windows

package tray

import (
	"fmt"
	"os/exec"
	"time"

	"github.com/getlantern/systray"
)

func Supported() bool { return true }

// Run shows the tray icon and blocks until Quit is selected from the menu.
// statusFn is polled every couple seconds to refresh the icon/tooltip;
// setRunning(false/true) is called when the user picks Pause/Resume; quit is
// called once, when the user picks Quit, before the tray icon is torn down.
func Run(statusFn func() Status, setRunning func(bool), quit func()) {
	systray.Run(func() {
		onReady(statusFn, setRunning, quit)
	}, func() {})
}

func onReady(statusFn func() Status, setRunning func(bool), quit func()) {
	// LogDir/LogFile are fixed for the life of the process, so a single
	// snapshot up front is enough for the menu actions below.
	initial := statusFn()

	systray.SetTooltip("Network Checker")

	mStatus := systray.AddMenuItem("Status: starting...", "current connectivity status")
	mStatus.Disable()
	systray.AddSeparator()
	mToggle := systray.AddMenuItem("Pause monitoring", "pause or resume connectivity monitoring")
	systray.AddSeparator()
	mOpenFolder := systray.AddMenuItem("Open log folder", "open the folder containing the outage log")
	mOpenFile := systray.AddMenuItem("Open log file", "open the current outage log file")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "stop network-checker")

	running := true

	refresh := func() {
		s := statusFn()
		running = s.Running

		switch {
		case !s.Running:
			systray.SetIcon(dotIcon(colorGray))
			mStatus.SetTitle(fmt.Sprintf("Status: paused (target %s)", s.Target))
			mToggle.SetTitle("Resume monitoring")
		case s.Connected:
			systray.SetIcon(dotIcon(colorGreen))
			mStatus.SetTitle(fmt.Sprintf("Status: OK — %.0fms to %s", s.LatencyMs, s.Target))
			mToggle.SetTitle("Pause monitoring")
		default:
			systray.SetIcon(dotIcon(colorRed))
			mStatus.SetTitle(fmt.Sprintf("Status: unreachable — %s", s.Target))
			mToggle.SetTitle("Pause monitoring")
		}
	}
	refresh()

	ticker := time.NewTicker(2 * time.Second)
	go func() {
		for range ticker.C {
			refresh()
		}
	}()

	go func() {
		for {
			select {
			case <-mToggle.ClickedCh:
				setRunning(!running)
				refresh()
			case <-mOpenFolder.ClickedCh:
				openFolder(initial.LogDir)
			case <-mOpenFile.ClickedCh:
				openInNotepad(initial.LogFile)
			case <-mQuit.ClickedCh:
				ticker.Stop()
				quit()
				systray.Quit()
				return
			}
		}
	}()
}

// openFolder opens path in Explorer. Fire-and-forget: explorer.exe's own
// exit code is unreliable, and this is a best-effort UX action, so errors
// are ignored.
func openFolder(path string) {
	_ = exec.Command("explorer", path).Start()
}

// openInNotepad opens path in Notepad directly rather than relying on the
// shell's file association for .log, which isn't registered on every
// Windows install (explorer.exe <file> silently no-ops in that case).
// Notepad ships with every Windows install, so this always works.
func openInNotepad(path string) {
	_ = exec.Command("notepad.exe", path).Start()
}
