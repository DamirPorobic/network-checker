// Command network-checker monitors network connectivity to a configurable
// target and logs outages/latency degradation to a rotating log file. It is
// portable (no installer) and self-registers to start at user logon.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/damirporobic/network-checker/internal/autostart"
	"github.com/damirporobic/network-checker/internal/config"
	"github.com/damirporobic/network-checker/internal/monitor"
	"github.com/damirporobic/network-checker/internal/netinfo"
	"github.com/damirporobic/network-checker/internal/notify"
	"github.com/damirporobic/network-checker/internal/outlog"
	"github.com/damirporobic/network-checker/internal/probe"
	"github.com/damirporobic/network-checker/internal/tray"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	exeDir, exePath, err := exeLocation()
	if err != nil {
		log.Fatalf("resolving executable location: %v", err)
	}

	configFlag := flag.String("config", filepath.Join(exeDir, "config.json"), "path to config.json")
	installFlag := flag.Bool("install", false, "register network-checker to start at user logon, then exit")
	uninstallFlag := flag.Bool("uninstall", false, "remove the startup registration, then exit")
	statusFlag := flag.Bool("status", false, "print startup-registration status and config path, then exit")
	versionFlag := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	switch {
	case *versionFlag:
		fmt.Println(version)
		return
	case *installFlag:
		if err := autostart.Install(exePath); err != nil {
			log.Fatalf("install failed: %v", err)
		}
		fmt.Println("startup registration installed")
		return
	case *uninstallFlag:
		if err := autostart.Uninstall(); err != nil {
			log.Fatalf("uninstall failed: %v", err)
		}
		fmt.Println("startup registration removed")
		return
	case *statusFlag:
		installed, err := autostart.IsInstalled()
		if err != nil {
			log.Fatalf("checking status failed: %v", err)
		}
		fmt.Printf("startup registered: %v\nconfig: %s\n", installed, *configFlag)
		return
	}

	run(exeDir, exePath, *configFlag)
}

func run(exeDir, exePath, configPath string) {
	if installed, err := autostart.IsInstalled(); err != nil {
		log.Printf("warning: could not check startup registration: %v", err)
	} else if !installed {
		if err := autostart.Install(exePath); err != nil {
			log.Printf("warning: self-registration for startup failed: %v", err)
		} else {
			log.Printf("registered to start automatically at user logon")
		}
	}

	cfg, err := config.LoadOrCreate(configPath)
	if err != nil {
		log.Fatalf("loading config: %v", err)
	}

	logFile := cfg.LogPath(exeDir)
	logDir := filepath.Dir(logFile)

	logger := outlog.New(logFile, cfg.Log.MaxSizeMb, cfg.Log.MaxFiles)
	defer logger.Close()

	notifier := notify.New(cfg.Notifications)

	target := net.JoinHostPort(cfg.TargetHost, strconv.Itoa(cfg.TargetPort))
	probeFn := func() (bool, float64) {
		result := probe.TCP(cfg.TargetHost, cfg.TargetPort, time.Duration(cfg.ProbeTimeoutMs)*time.Millisecond)
		return result.OK, result.LatencyMs
	}
	netinfoFn := func() (string, string) {
		conn := netinfo.Detect(cfg.TargetHost, cfg.TargetPort)
		return conn.Interface, conn.SSID
	}

	m := monitor.New(cfg, target, probeFn, netinfoFn, []monitor.EventSink{logger, notifier})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("network-checker %s monitoring %s every %ds", version, target, cfg.CheckIntervalSeconds)
	startTime := time.Now()
	logger.AppStart(target, cfg.CheckIntervalSeconds)

	if tray.Supported() {
		go m.Run(ctx)
		tray.Run(
			func() tray.Status {
				r := m.LastResult()
				return tray.Status{
					Running:   !m.Paused(),
					Connected: r.OK,
					LatencyMs: r.LatencyMs,
					Target:    target,
					LogDir:    logDir,
					LogFile:   logFile,
				}
			},
			func(running bool) {
				if running {
					m.Resume()
				} else {
					m.Pause()
				}
			},
			stop,
		)
	} else {
		m.Run(ctx)
	}

	logger.AppStop(target, time.Since(startTime))
	log.Printf("network-checker stopped after %s", time.Since(startTime))
}

func exeLocation() (dir, path string, err error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return "", "", err
	}
	return filepath.Dir(exePath), exePath, nil
}
