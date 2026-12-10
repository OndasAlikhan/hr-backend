package config

import "os"

type Config struct {
	HTTPPort    string
	PostgresDSN string
	CronSpec    string
}

func Load() Config {
	return Config{
		HTTPPort:    env("HTTP_PORT", "8080"),
		PostgresDSN: env("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/hr?sslmode=disable"),
		CronSpec:    env("CRON_SPEC", "@every 1m"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
