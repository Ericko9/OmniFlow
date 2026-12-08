// Package config memuat parameter konfigurasi untuk inventory-service.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config menyimpan pengaturan operasional inventory-service.
type Config struct {
	ServiceName              string
	Environment              string
	Port                     string
	LogLevel                 string
	PostgresDSN              string
	RedisAddr                string
	RabbitMQURL              string
	DefaultLowStockThreshold int
}

// Load memuat konfigurasi inventory-service dari environment variables.
func Load() Config {
	pgHost := getEnv("POSTGRES_HOST", "127.0.0.1")
	pgPort := getEnv("POSTGRES_PORT", "5432")
	pgUser := getEnv("POSTGRES_USER", "omniflow")
	pgPass := getEnv("POSTGRES_PASSWORD", "omniflow_secret_dev")
	pgDB := getEnv("INVENTORY_DB_NAME", "omniflow_inventory")

	defaultDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", pgUser, pgPass, pgHost, pgPort, pgDB)

	return Config{
		ServiceName:              getEnv("SERVICE_NAME", "inventory-service"),
		Environment:              getEnv("APP_ENV", "development"),
		Port:                     getEnv("INVENTORY_SERVICE_PORT", "8082"),
		LogLevel:                 getEnv("LOG_LEVEL", "info"),
		PostgresDSN:              getEnv("INVENTORY_POSTGRES_DSN", defaultDSN),
		RedisAddr:                getEnv("REDIS_HOST", "127.0.0.1") + ":" + getEnv("REDIS_PORT", "6379"),
		RabbitMQURL:              getEnv("RABBITMQ_URL", "amqp://omniflow:omniflow_mq_secret@127.0.0.1:5672/%2fomniflow"),
		DefaultLowStockThreshold: getIntEnv("DEFAULT_LOW_STOCK_THRESHOLD", 10),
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
		if parsed, err := strconv.Atoi(val); err == nil && parsed >= 0 {
			return parsed
		}
	}
	return fallback
}
