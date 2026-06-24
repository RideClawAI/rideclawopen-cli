package client

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadConfigUsesHomeRideclawConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("RIDECLAW_BASE_URL", "")
	t.Setenv("RIDECLAW_TOKEN", "")

	cfg := &Config{
		BaseURL: "https://api.example.test",
		Token:   "rdak_test_1234567890",
		Profile: "sandbox",
	}

	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig() error = %v", err)
	}

	info, err := os.Stat(filepath.Join(home, ".rideclaw", "config.yaml"))
	if err != nil {
		t.Fatalf("config file not created: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("config file mode = %v, want 0600", got)
	}

	loaded, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if *loaded != *cfg {
		t.Fatalf("LoadConfig() = %#v, want %#v", loaded, cfg)
	}
}

func TestLoadConfigAppliesEnvironmentOverrides(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if err := SaveConfig(&Config{
		BaseURL: "https://api.example.test",
		Token:   "rdak_test_file",
		Profile: "sandbox",
	}); err != nil {
		t.Fatalf("SaveConfig() error = %v", err)
	}

	t.Setenv("RIDECLAW_BASE_URL", "https://override.example.test")
	t.Setenv("RIDECLAW_TOKEN", "rdak_live_env")

	loaded, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if loaded.BaseURL != "https://override.example.test" {
		t.Fatalf("BaseURL = %q", loaded.BaseURL)
	}
	if loaded.Token != "rdak_live_env" {
		t.Fatalf("Token = %q", loaded.Token)
	}
}
