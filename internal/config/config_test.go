package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nullcroft/namecheap-domain-exporter/internal/namecheap"
)

func TestLoadFromExplicitFileAndEnvOverride(t *testing.T) {
	clearConfigEnv(t)

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	writeFile(t, configPath, `
namecheap:
  api_user: "file-user"
  api_key: "file-key"
  username: "file-username"
  client_ip: "203.0.113.10"
  endpoint: "https://api.sandbox.namecheap.com/xml.response"
  page_size: 25
  timeout: "2s"
server:
  address: ":9090"
  metrics_path: "/custom-metrics"
refresh_interval: "30m"
`)

	t.Setenv("NDT_CONFIG", configPath)
	t.Setenv("NDT_NAMECHEAP_API_KEY", "env-key")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Namecheap.APIUser != "file-user" {
		t.Fatalf("APIUser = %q, want file-user", cfg.Namecheap.APIUser)
	}
	if cfg.Namecheap.APIKey != "env-key" {
		t.Fatalf("APIKey = %q, want env-key", cfg.Namecheap.APIKey)
	}
	if cfg.Namecheap.Endpoint != "https://api.sandbox.namecheap.com/xml.response" {
		t.Fatalf("Endpoint = %q", cfg.Namecheap.Endpoint)
	}
	if cfg.Namecheap.PageSize != 25 {
		t.Fatalf("PageSize = %d, want 25", cfg.Namecheap.PageSize)
	}
	if cfg.Namecheap.Timeout != 2*time.Second {
		t.Fatalf("Timeout = %s, want 2s", cfg.Namecheap.Timeout)
	}
	if cfg.Server.Address != ":9090" {
		t.Fatalf("Address = %q, want :9090", cfg.Server.Address)
	}
	if cfg.Server.MetricsPath != "/custom-metrics" {
		t.Fatalf("MetricsPath = %q, want /custom-metrics", cfg.Server.MetricsPath)
	}
	if cfg.RefreshInterval != 30*time.Minute {
		t.Fatalf("RefreshInterval = %s, want 30m", cfg.RefreshInterval)
	}
}

func TestLoadFromExecutableDirectory(t *testing.T) {
	clearConfigEnv(t)

	configPath := configPathInExecutableDir(t)
	writeFile(t, configPath, `
namecheap:
  api_user: "same-dir-user"
  api_key: "same-dir-key"
  username: "same-dir-username"
  client_ip: "203.0.113.20"
`)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Namecheap.APIUser != "same-dir-user" {
		t.Fatalf("APIUser = %q, want same-dir-user", cfg.Namecheap.APIUser)
	}
	if cfg.Namecheap.APIKey != "same-dir-key" {
		t.Fatalf("APIKey = %q, want same-dir-key", cfg.Namecheap.APIKey)
	}
	if cfg.Namecheap.Endpoint != namecheap.DefaultEndpoint {
		t.Fatalf("Endpoint = %q, want %q", cfg.Namecheap.Endpoint, namecheap.DefaultEndpoint)
	}
	if cfg.Namecheap.PageSize != namecheap.DefaultPageSize {
		t.Fatalf("PageSize = %d, want %d", cfg.Namecheap.PageSize, namecheap.DefaultPageSize)
	}
	if cfg.Server.MetricsPath != "/metrics" {
		t.Fatalf("MetricsPath = %q, want /metrics", cfg.Server.MetricsPath)
	}
}

func clearConfigEnv(t *testing.T) {
	t.Helper()

	for _, key := range []string{
		"NDT_CONFIG",
		"NDT_NAMECHEAP_API_USER",
		"NDT_NAMECHEAP_API_KEY",
		"NDT_NAMECHEAP_USERNAME",
		"NDT_NAMECHEAP_CLIENT_IP",
		"NDT_NAMECHEAP_ENDPOINT",
		"NDT_NAMECHEAP_PAGE_SIZE",
		"NDT_NAMECHEAP_TIMEOUT",
		"NDT_SERVER_ADDRESS",
		"NDT_SERVER_METRICS_PATH",
		"NDT_REFRESH_INTERVAL",
	} {
		t.Setenv(key, "")
	}
}

func configPathInExecutableDir(t *testing.T) string {
	t.Helper()

	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable() error = %v", err)
	}

	configPath := filepath.Join(filepath.Dir(executable), "config.yaml")
	original, err := os.ReadFile(configPath)
	if err == nil {
		t.Cleanup(func() {
			if err := os.WriteFile(configPath, original, 0600); err != nil {
				t.Errorf("restore executable-dir config: %v", err)
			}
		})
		return configPath
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("read executable-dir config: %v", err)
	}

	t.Cleanup(func() {
		if err := os.Remove(configPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Errorf("remove executable-dir config: %v", err)
		}
	})
	return configPath
}

func writeFile(t *testing.T, path string, contents string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(strings.TrimSpace(contents)+"\n"), 0600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
