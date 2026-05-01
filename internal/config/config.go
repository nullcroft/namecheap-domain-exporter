package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nullcroft/namecheap-domain-exporter/internal/namecheap"
	"github.com/spf13/viper"
)

type Config struct {
	Namecheap       namecheap.Config
	Server          ServerConfig
	RefreshInterval time.Duration
}

type ServerConfig struct {
	Address     string
	MetricsPath string
}

func Load() (Config, error) {
	v := viper.New()
	v.SetConfigType("yaml")
	v.SetEnvPrefix("NDT")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetDefault("namecheap.endpoint", namecheap.DefaultEndpoint)
	v.SetDefault("namecheap.page_size", namecheap.DefaultPageSize)
	v.SetDefault("namecheap.timeout", "10s")
	v.SetDefault("server.address", ":8080")
	v.SetDefault("server.metrics_path", "/metrics")
	v.SetDefault("refresh_interval", "1h")

	for _, key := range []string{
		"namecheap.api_user",
		"namecheap.api_key",
		"namecheap.username",
		"namecheap.client_ip",
		"namecheap.endpoint",
		"namecheap.page_size",
		"namecheap.timeout",
		"server.address",
		"server.metrics_path",
		"refresh_interval",
	} {
		if err := v.BindEnv(key); err != nil {
			return Config{}, fmt.Errorf("bind env %s: %w", key, err)
		}
	}

	if configFile := os.Getenv("NDT_CONFIG"); configFile != "" {
		v.SetConfigFile(configFile)
	} else {
		v.SetConfigName("config")
		executable, err := os.Executable()
		if err != nil {
			return Config{}, fmt.Errorf("get executable path: %w", err)
		}
		v.AddConfigPath(filepath.Dir(executable))
	}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := errors.AsType[viper.ConfigFileNotFoundError](err); !ok {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
	}

	refreshInterval, err := parseDuration(v.GetString("refresh_interval"), "refresh_interval")
	if err != nil {
		return Config{}, err
	}

	timeout, err := parseDuration(v.GetString("namecheap.timeout"), "namecheap.timeout")
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Namecheap: namecheap.Config{
			APIUser:  v.GetString("namecheap.api_user"),
			APIKey:   v.GetString("namecheap.api_key"),
			Username: v.GetString("namecheap.username"),
			ClientIP: v.GetString("namecheap.client_ip"),
			Endpoint: v.GetString("namecheap.endpoint"),
			PageSize: v.GetInt("namecheap.page_size"),
			Timeout:  timeout,
		},
		Server: ServerConfig{
			Address:     v.GetString("server.address"),
			MetricsPath: v.GetString("server.metrics_path"),
		},
		RefreshInterval: refreshInterval,
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func parseDuration(value string, key string) (time.Duration, error) {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}
	return duration, nil
}

func (c Config) validate() error {
	if err := c.Namecheap.Validate(); err != nil {
		return err
	}
	if c.Server.Address == "" {
		return errors.New("server.address must not be empty")
	}
	if !strings.HasPrefix(c.Server.MetricsPath, "/") {
		return errors.New("server.metrics_path must start with /")
	}
	return nil
}
