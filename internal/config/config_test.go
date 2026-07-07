package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOrCreate_CreatesDefaultsWhenMissing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	cfg, err := LoadOrCreate(path)
	if err != nil {
		t.Fatalf("LoadOrCreate: %v", err)
	}
	if cfg != Default() {
		t.Errorf("expected defaults, got %+v", cfg)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected config file to be created: %v", err)
	}
}

func TestLoadOrCreate_LoadsExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	cfg := Default()
	cfg.TargetHost = "example.com"
	cfg.TargetPort = 8443
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := LoadOrCreate(path)
	if err != nil {
		t.Fatalf("LoadOrCreate: %v", err)
	}
	if loaded.TargetHost != "example.com" || loaded.TargetPort != 8443 {
		t.Errorf("loaded config doesn't match saved values: %+v", loaded)
	}
}

func TestValidate_RejectsBothChecksDisabled(t *testing.T) {
	cfg := Default()
	cfg.Checks.Loss = false
	cfg.Checks.Latency = false

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error when both checks.loss and checks.latency are disabled")
	}
}

func TestValidate_AcceptsOnlyOneCheckEnabled(t *testing.T) {
	cfg := Default()
	cfg.Checks.Loss = true
	cfg.Checks.Latency = false

	if err := cfg.Validate(); err != nil {
		t.Errorf("expected valid config, got: %v", err)
	}
}

func TestLogPath_ResolvesRelativeToBaseDir(t *testing.T) {
	cfg := Default()
	cfg.Log.Directory = "./logs"
	cfg.Log.FileName = "outages.log"

	got := cfg.LogPath("/base/dir")
	want := filepath.Join("/base/dir", "logs", "outages.log")
	if got != want {
		t.Errorf("LogPath = %q, want %q", got, want)
	}
}
