package config

import "os"

type Config struct {
	HTTPPort          string
	PostgresDSN       string
	AuthMode          string
	KeycloakClientID  string
	KeycloakJWKSURL   string
	SobesBaseURL      string
	SobesToken        string
	SobesSyncInterval string
}

func Load() Config {
	return Config{
		HTTPPort:          env("HTTP_PORT", "8080"),
		PostgresDSN:       env("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/hr?sslmode=disable"),
		AuthMode:          env("AUTH_MODE", "demo"),
		KeycloakClientID:  env("KEYCLOAK_CLIENT_ID", "blog-admin"),
		KeycloakJWKSURL:   env("KEYCLOAK_JWKS_URL", ""),
		SobesBaseURL:      env("SOBES_BASE_URL", "http://localhost:4010"),
		SobesToken:        env("SOBES_TOKEN", "mock-token"),
		SobesSyncInterval: env("SOBES_SYNC_INTERVAL", "24h"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
