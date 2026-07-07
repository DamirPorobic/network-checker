// Package config loads and validates the network-checker configuration file,
// creating a default one on first run so the tool works out of the box.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	TargetHost           string        `json:"target_host"`
	TargetPort           int           `json:"target_port"`
	CheckIntervalSeconds int           `json:"check_interval_seconds"`
	ProbeTimeoutMs       int           `json:"probe_timeout_ms"`
	Checks               ChecksConfig  `json:"checks"`
	Loss                 LossConfig    `json:"loss"`
	Latency              LatencyConfig `json:"latency"`
	Log                  LogConfig     `json:"log"`
	Notifications        NotifyConfig  `json:"notifications"`
}

type ChecksConfig struct {
	Loss    bool `json:"loss"`
	Latency bool `json:"latency"`
}

type LossConfig struct {
	ConsecutiveFailuresForOutage int `json:"consecutive_failures_for_outage"`
}

type LatencyConfig struct {
	ThresholdMs               float64 `json:"threshold_ms"`
	ConsecutiveHighForDegraded int     `json:"consecutive_high_for_degraded"`
}

type LogConfig struct {
	Directory string `json:"directory"`
	FileName  string `json:"file_name"`
	MaxFiles  int    `json:"max_files"`
	MaxSizeMb int    `json:"max_size_mb"`
}

type NotifyConfig struct {
	OnOutageStart      bool `json:"on_outage_start"`
	OnOutageEnd        bool `json:"on_outage_end"`
	OnLatencyDegraded  bool `json:"on_latency_degraded"`
	OnLatencyRecovered bool `json:"on_latency_recovered"`
}

func Default() Config {
	return Config{
		TargetHost:           "1.1.1.1",
		TargetPort:           443,
		CheckIntervalSeconds: 5,
		ProbeTimeoutMs:       2000,
		Checks: ChecksConfig{
			Loss:    true,
			Latency: true,
		},
		Loss: LossConfig{
			ConsecutiveFailuresForOutage: 3,
		},
		Latency: LatencyConfig{
			ThresholdMs:                150,
			ConsecutiveHighForDegraded: 3,
		},
		Log: LogConfig{
			Directory: "./logs",
			FileName:  "outages.log",
			MaxFiles:  14,
			MaxSizeMb: 5,
		},
		Notifications: NotifyConfig{
			OnOutageStart:      true,
			OnOutageEnd:        true,
			OnLatencyDegraded:  true,
			OnLatencyRecovered: true,
		},
	}
}

// LoadOrCreate reads the config at path, creating it with defaults if it
// doesn't exist yet.
func LoadOrCreate(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		cfg := Default()
		if err := Save(path, cfg); err != nil {
			return Config{}, fmt.Errorf("writing default config: %w", err)
		}
		return cfg, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("reading config: %w", err)
	}

	cfg := Default()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parsing config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config: %w", err)
	}
	return cfg, nil
}

func Save(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (c Config) Validate() error {
	if !c.Checks.Loss && !c.Checks.Latency {
		return fmt.Errorf("at least one of checks.loss or checks.latency must be enabled")
	}
	if c.TargetHost == "" {
		return fmt.Errorf("target_host must not be empty")
	}
	if c.TargetPort <= 0 || c.TargetPort > 65535 {
		return fmt.Errorf("target_port must be between 1 and 65535")
	}
	if c.CheckIntervalSeconds <= 0 {
		return fmt.Errorf("check_interval_seconds must be positive")
	}
	if c.ProbeTimeoutMs <= 0 {
		return fmt.Errorf("probe_timeout_ms must be positive")
	}
	if c.Checks.Loss && c.Loss.ConsecutiveFailuresForOutage <= 0 {
		return fmt.Errorf("loss.consecutive_failures_for_outage must be positive when checks.loss is enabled")
	}
	if c.Checks.Latency && c.Latency.ConsecutiveHighForDegraded <= 0 {
		return fmt.Errorf("latency.consecutive_high_for_degraded must be positive when checks.latency is enabled")
	}
	return nil
}

// LogPath resolves the configured log directory (relative paths are
// resolved against baseDir, typically the executable's directory) and
// returns the full path to the log file.
func (c Config) LogPath(baseDir string) string {
	dir := c.Log.Directory
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(baseDir, dir)
	}
	return filepath.Join(dir, c.Log.FileName)
}
