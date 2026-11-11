// Package config memuat konfigurasi environment untuk auth-service.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config menyimpan parameter operasional auth-service.
type Config struct {
	ServiceName      string
	Environment      string
	Port             string
	LogLevel         string
	PostgresDSN      string
	RedisAddr        string
	RedisPassword    string
	RabbitMQURL      string
	JWTAccessSecret  string
	JWTRefreshSecret string
	AccessTokenTTL   time.Duration
	RefreshTokenTTL  time.Duration
}

// Load memuat konfigurasi auth-service dari environment variable.
func Load() Config {
	pgHost := getEnv("POSTGRES_HOST", "127.0.0.1")
	pgPort := getEnv("POSTGRES_PORT", "5432")
	pgUser := getEnv("POSTGRES_USER", "omniflow")
	pgPass := getEnv("POSTGRES_PASSWORD", "omniflow_secret_dev")
	pgDB := getEnv("AUTH_DB_NAME", "omniflow_auth")

	defaultDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", pgUser, pgPass, pgHost, pgPort, pgDB)

	accessMinutes := getIntEnv("JWT_ACCESS_TTL_MINUTES", 15)
	refreshHours := getIntEnv("JWT_REFRESH_TTL_HOURS", 168)

	return Config{
		ServiceName:      getEnv("SERVICE_NAME", "auth-service"),
		Environment:      getEnv("APP_ENV", "development"),
		Port:             getEnv("AUTH_SERVICE_PORT", "8081"),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		PostgresDSN:      getEnv("AUTH_POSTGRES_DSN", defaultDSN),
		RedisAddr:        getEnv("REDIS_HOST", "127.0.0.1") + ":" + getEnv("REDIS_PORT", "6379"),
		RedisPassword:    getEnv("REDIS_PASSWORD", "omniflow_redis_secret"),
		RabbitMQURL:      getEnv("RABBITMQ_URL", "amqp://omniflow:omniflow_mq_secret@127.0.0.1:5672/%2fomniflow"),
		JWTAccessSecret:  getEnv("JWT_ACCESS_SECRET", "change_me_in_production_access_secret_key_32b"),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", "change_me_in_production_refresh_secret_key_32b"),
		AccessTokenTTL:   time.Duration(accessMinutes) * time.Minute,
		RefreshTokenTTL:  time.Duration(refreshHours) * time.Hour,
	}
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}
