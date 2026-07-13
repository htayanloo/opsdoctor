package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	// Clear env var overrides if set
	os.Unsetenv("OPSDOCTOR_THEME")
	os.Unsetenv("OPSDOCTOR_WORKER_COUNT")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if cfg.Theme != "dark" {
		t.Errorf("Expected theme to be 'dark', got %s", cfg.Theme)
	}

	if cfg.WorkerCount != 4 {
		t.Errorf("Expected worker count to be 4, got %d", cfg.WorkerCount)
	}

	if len(cfg.DNSResolvers) == 0 {
		t.Errorf("Expected DNS resolvers list to be populated")
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	os.Setenv("OPSDOCTOR_THEME", "light")
	os.Setenv("OPSDOCTOR_WORKER_COUNT", "10")
	defer func() {
		os.Unsetenv("OPSDOCTOR_THEME")
		os.Unsetenv("OPSDOCTOR_WORKER_COUNT")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if cfg.Theme != "light" {
		t.Errorf("Expected theme to be overridden to 'light', got %s", cfg.Theme)
	}

	if cfg.WorkerCount != 10 {
		t.Errorf("Expected worker count to be overridden to 10, got %d", cfg.WorkerCount)
	}
}
