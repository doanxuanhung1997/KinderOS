// Package config loads application configuration from environment variables.
// Wiring is centralized in the composition root (cmd/api/main.go).
package config

import (
	"fmt"
	"os"
	"time"
)

// Config holds all runtime configuration for preschool-api.
type Config struct {
	AppEnv   string // local | staging | production
	HTTPPort string

	DatabaseURL string
	RedisURL    string

	// JWTSecret is used to verify access-token signatures locally (ADR-009:
	// the identity module lives in-process, no remote call per request).
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	// DefaultTimezone is the fallback business-day timezone for a school
	// when schools.timezone is not set (ADR-012, layer 2).
	DefaultTimezone string
}

// Load reads configuration from the environment, applying sane defaults for
// local development. It returns an error only for values that cannot have a
// safe default in a running service.
func Load() (*Config, error) {
	cfg := &Config{
		AppEnv:          env("APP_ENV", "local"),
		HTTPPort:        env("HTTP_PORT", "8080"),
		DatabaseURL:     env("DATABASE_URL", "postgres://kinderos:kinderos@localhost:5433/kinderos?sslmode=disable"),
		RedisURL:        env("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:       env("JWT_SECRET", ""),
		AccessTokenTTL:  envDuration("ACCESS_TOKEN_TTL", time.Hour),
		RefreshTokenTTL: envDuration("REFRESH_TOKEN_TTL", 30*24*time.Hour),
		DefaultTimezone: env("DEFAULT_TIMEZONE", "Asia/Ho_Chi_Minh"),
	}

	if cfg.AppEnv != "local" && cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required outside local env")
	}
	if _, err := time.LoadLocation(cfg.DefaultTimezone); err != nil {
		return nil, fmt.Errorf("invalid DEFAULT_TIMEZONE %q: %w", cfg.DefaultTimezone, err)
	}

	return cfg, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
