package config

import (
	"os"
	"time"
)

type Config struct {
	Addr          string
	DSN           string
	JWTSecret     string
	LogMode       string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
	DefaultTenant string
}

func Load() Config {
	return Config{
		Addr:          ":" + env("IAM_PORT", "8080"),
		DSN:           envAny([]string{"IAM_DSN", "USERS_DSN", "DATABASE_URL"}, ""),
		JWTSecret:     env("JWT_SECRET", "dev-secret"),
		LogMode:       env("LOG_MODE", "info"),
		AccessTTL:     15 * time.Minute,
		RefreshTTL:    24 * time.Hour,
		DefaultTenant: env("DEFAULT_TENANT_ID", "00000000-0000-0000-0000-000000000001"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envAny(keys []string, fallback string) string {
	for _, key := range keys {
		if v := os.Getenv(key); v != "" {
			return v
		}
	}
	return fallback
}
