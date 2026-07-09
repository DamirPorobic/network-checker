# network-checker

A small, portable, cross-platform network connectivity monitor. It periodically
probes a configurable target, logs outages and latency degradation to a
rotating log file, records which network interface (and Wi-Fi SSID, if
applicable) was active at the time, and pops a desktop notification on
connectivity changes.

No installer, no runtime dependencies — download the archive for your OS,
extract it, and run the binary.

## Features

- Cross-platform: Windows, Linux, macOS
- Starts automatically at user logon (self-registers on first run) — no manual setup
- Configurable target address/port
- Independently toggle tracking connection loss and/or latency
- Rotating log file with configurable location, size, and retention count
- Every log entry is timestamped and records the active network interface/SSID
- Desktop notifications on outage start/end and latency degraded/recovered (configurable)
- Windows: a system tray icon shows live status (color-coded) with a menu to pause/resume monitoring or quit
- Fully portable — single static binary, no installation

## Usage

Download the archive for your platform from the [Releases](../../releases) page,
extract it anywhere, and run the executable:

```
./network-checker
```

On first run it will:
1. Create `config.json` next to the executable with sensible defaults if one doesn't exist.
2. Register itself to start automatically at user logon (Windows Startup folder /
   systemd user unit / macOS LaunchAgent — no admin/root required).
3. Start monitoring in the foreground. On subsequent logons it starts automatically in the background.

Keep the extracted folder somewhere permanent (not a temp/Downloads folder you
might later delete) — the startup registration just points at the exe's path
at the time you installed it, so moving or deleting it afterwards breaks
autostart silently. If you relocate it, just run it once more from the new
location to re-register.

### System tray (Windows)

On Windows, the app shows a tray icon the whole time it's running — look in
the taskbar's hidden-icons overflow (the `^` arrow) if you don't see it right
away; Windows hides new tray icons there by default. The icon is color-coded
(green = connected, red = unreachable, gray = paused), and right-clicking it
gives:

- **Status** — current connectivity and latency at a glance
- **Pause monitoring / Resume monitoring** — stops or restarts probing without
  exiting the process (nothing is logged while paused)
- **Open log folder** — opens the folder containing the outage log in Explorer
- **Open log file** — opens the current outage log in Notepad
- **Quit** — stops monitoring and exits (logs `APP_STOP` first)

### Flags

| Flag | Description |
|---|---|
| `--config <path>` | Use a config file at a custom location (default: `config.json` next to the executable) |
| `--install` | Register the startup entry, then exit |
| `--uninstall` | Remove the startup entry, then exit |
| `--status` | Print whether startup registration is active and the config path in use |
| `--version` | Print the build version |

## Configuration

`config.json` (see [`config.sample.json`](config.sample.json)):

```json
{
  "target_host": "1.1.1.1",
  "target_port": 443,
  "check_interval_seconds": 5,
  "probe_timeout_ms": 2000,
  "checks": { "loss": true, "latency": true },
  "loss": { "consecutive_failures_for_outage": 3 },
  "latency": { "threshold_ms": 150, "consecutive_high_for_degraded": 3 },
  "log": { "directory": "./logs", "file_name": "outages.log", "max_files": 14, "max_size_mb": 5 },
  "notifications": {
    "on_outage_start": true,
    "on_outage_end": true,
    "on_latency_degraded": true,
    "on_latency_recovered": true
  }
}
```

| Field | Meaning |
|---|---|
| `target_host` / `target_port` | Address checked on every probe. Connectivity is measured via a TCP connect attempt, which needs no elevated privileges on any OS. |
| `check_interval_seconds` | How often to probe. |
| `probe_timeout_ms` | How long to wait for the TCP connect before treating it as a failure. |
| `checks.loss` / `checks.latency` | Independently enable/disable tracking connection loss and/or latency. At least one must be `true`. |
| `loss.consecutive_failures_for_outage` | Consecutive failed probes before an outage is logged (debounces single blips). |
| `latency.threshold_ms` / `latency.consecutive_high_for_degraded` | Latency (ms) considered "degraded", and how many consecutive high readings before it's logged. |
| `log.directory` | Where the rotating log file is written. Relative paths resolve next to the executable; absolute paths are used as-is. |
| `log.max_files` | Number of rotated backup log files kept. |
| `log.max_size_mb` | Size (MB) at which the current log file rotates. |
| `notifications.*` | Toggle desktop notifications per event type. |

## Log format

Only state *transitions* are logged (not one line per healthy check), plus an
`APP_START`/`APP_STOP` pair around every run so gaps in the log can be told
apart from a healthy connection: a period between an `APP_STOP` and the next
`APP_START` is time the tool wasn't running (machine off/asleep, killed,
etc.) and outages during it couldn't be observed, whereas silence *between*
an `APP_START` and `APP_STOP` means the tool was watching and connectivity
was fine.

```
time=2026-07-07T09:00:00Z level=INFO  event=APP_START target=1.1.1.1:443 check_interval_seconds=5
time=2026-07-07T14:32:10Z level=WARN event=OUTAGE_START target=1.1.1.1:443 interface=Wi-Fi ssid=HomeNet
time=2026-07-07T14:33:40Z level=INFO  event=OUTAGE_END   target=1.1.1.1:443 interface=Wi-Fi ssid=HomeNet duration=1m30s
time=2026-07-07T15:02:03Z level=WARN event=LATENCY_DEGRADED  target=1.1.1.1:443 interface=Wi-Fi ssid=HomeNet latency_ms=210
time=2026-07-07T15:03:11Z level=INFO  event=LATENCY_RECOVERED target=1.1.1.1:443 interface=Wi-Fi ssid=HomeNet duration=1m8s latency_ms=42
time=2026-07-07T18:00:00Z level=INFO  event=APP_STOP  target=1.1.1.1:443 uptime=9h0m0s
```

`APP_STOP` is only written on a graceful shutdown (logoff, `Ctrl+C`, service
stop). An abrupt termination (power loss, force-kill) won't have a matching
`APP_STOP` line — the next `APP_START` on relaunch is still there to bound
the gap from the other side.

## Building from source

Requires Go 1.22+.

```
go build -o network-checker ./cmd/network-checker
```

Cross-compiling for all supported platforms:

```
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o dist/network-checker-windows-amd64.exe ./cmd/network-checker
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -o dist/network-checker-linux-amd64        ./cmd/network-checker
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -o dist/network-checker-linux-arm64        ./cmd/network-checker
CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -o dist/network-checker-darwin-amd64       ./cmd/network-checker
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -o dist/network-checker-darwin-arm64       ./cmd/network-checker
```

## Notes and known limitations

- Wi-Fi SSID detection is best-effort and shells out to OS tools (`netsh` on
  Windows, `nmcli` on Linux, `networksetup` on macOS). If those tools are
  missing or the active connection isn't Wi-Fi, the SSID field is left blank
  and only the interface name is logged.
- Auto-start registers at **user logon**, not full system boot-before-login.
  On Linux, if you want it running even without an active login session, run
  `loginctl enable-linger $USER` once (not done automatically, as it can
  require elevated rights on some systems).
- On Windows, autostart uses a launcher in the per-user Startup folder
  (`%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup`) rather than
  Task Scheduler, since Task Scheduler task creation can be blocked by local
  policy for non-admin accounts — the Startup folder cannot be. A brief
  console flash at logon is expected and harmless.
- Running `--uninstall` only removes the startup registration; it does not
  delete `config.json` or the log directory.

## License

[MIT](LICENSE)
