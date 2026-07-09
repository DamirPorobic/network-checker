//go:build windows

package tray

import (
	"fmt"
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
	systray.SetTooltip("Network Checker")

	mStatus := systray.AddMenuItem("Status: starting...", "current connectivity status")
	mStatus.Disable()
	systray.AddSeparator()
	mToggle := systray.AddMenuItem("Pause monitoring", "pause or resume connectivity monitoring")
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
			case <-mQuit.ClickedCh:
				ticker.Stop()
				quit()
				systray.Quit()
				return
			}
		}
	}()
}
