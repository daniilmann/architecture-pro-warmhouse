package config

import "os"

type Config struct {
	Addr           string
	DSN            string
	IAMValidateURL string
	NATSURL        string
	LogMode        string
}

func Load() Config {
	return Config{
		Addr:           ":" + env("DEVICES_PORT", "8081"),
		DSN:            envAny([]string{"DEVICES_DSN", "DATABASE_URL"}, ""),
		IAMValidateURL: env("IAM_VALIDATE_URL", "http://localhost:8080/auth/validate"),
		NATSURL:        env("NATS_URL", "nats://localhost:4222"),
		LogMode:        env("LOG_MODE", "info"),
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
