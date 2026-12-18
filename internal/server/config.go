// Package server loads production configuration and manages the HTTP server lifecycle.
package server

import (
	"fmt"
	"strings"
	"time"
)

// Config holds the runtime configuration for the Food Ordering API.
type Config struct {
	ListenAddr        string
	DatabaseURL       string
	RestaurantBaseURL string
	ShutdownTimeout   time.Duration
}

// LoadConfig parses and validates Config from environment lookups.
func LoadConfig(getenv func(string) string) (Config, error) {
	cfg := Config{
		ListenAddr:      ":8080",
		ShutdownTimeout: 5 * time.Second,
	}

	if v := strings.TrimSpace(getenv("LISTEN_ADDR")); v != "" {
		cfg.ListenAddr = v
	}
	cfg.DatabaseURL = strings.TrimSpace(getenv("DATABASE_URL"))
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	cfg.RestaurantBaseURL = strings.TrimRight(strings.TrimSpace(getenv("RESTAURANT_BASE_URL")), "/")
	if cfg.RestaurantBaseURL == "" {
		return Config{}, fmt.Errorf("RESTAURANT_BASE_URL is required")
	}

	if v := strings.TrimSpace(getenv("SHUTDOWN_TIMEOUT")); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be a positive duration: %q", v)
		}
		cfg.ShutdownTimeout = d
	}

	return cfg, nil
}
