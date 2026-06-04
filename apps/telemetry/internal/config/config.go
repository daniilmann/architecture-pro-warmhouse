package config

import (
	"os"
	"strconv"
)

type Config struct {
	Addr               string
	DSN                string
	DevicesTriggersURL string
	NATSURL            string
	LogMode            string
	RepositoryCapacity int
	RepositoryBatch    int
}

func Load() Config {
	return Config{
		Addr:               ":" + env("TELEMETRY_PORT", "8082"),
		DSN:                envAny([]string{"TELEMETRY_DSN", "DATABASE_URL"}, ""),
		DevicesTriggersURL: env("DEVICES_TRIGGERS_URL", "http://localhost:8081/internal/triggers"),
		NATSURL:            env("NATS_URL", "nats://localhost:4222"),
		LogMode:            env("LOG_MODE", "info"),
		RepositoryCapacity: envInt("TELEMETRY_REPOSITORY_CAPACITY", 256),
		RepositoryBatch:    envInt("TELEMETRY_REPOSITORY_BATCH", 32),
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

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}
