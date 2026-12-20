package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Host            string
	Port            string
	DBDriver        string
	DBDSN           string
	MaxBodyBytes    int64
	DefaultPageSize int
	MaxPageSize     int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	RedactedHeaders map[string]struct{}
}

func Load() Config {
	return Config{
		Host:            env("APP_HOST", "0.0.0.0"),
		Port:            env("APP_PORT", "8080"),
		DBDriver:        strings.ToLower(env("DB_DRIVER", "sqlite")),
		DBDSN:           env("DB_DSN", "./data/requests.db"),
		MaxBodyBytes:    envInt64("API_MAX_BODY_SIZE", 10*1024*1024),
		DefaultPageSize: envInt("API_DEFAULT_PAGE_SIZE", 50),
		MaxPageSize:     envInt("API_MAX_PAGE_SIZE", 500),
		ReadTimeout:     15 * time.Second,
		WriteTimeout:    30 * time.Second,
		IdleTimeout:     60 * time.Second,
		RedactedHeaders: parseHeaderSet(env("API_REDACT_HEADERS", "Authorization,Cookie,Set-Cookie,Proxy-Authorization")),
	}
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(env(key, ""))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func envInt64(key string, fallback int64) int64 {
	value, err := strconv.ParseInt(env(key, ""), 10, 64)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func parseHeaderSet(value string) map[string]struct{} {
	result := make(map[string]struct{})
	for _, name := range strings.Split(value, ",") {
		name = strings.ToLower(strings.TrimSpace(name))
		if name != "" {
			result[name] = struct{}{}
		}
	}
	return result
}
