// Package config memuat dan memvalidasi konfigurasi environment untuk gateway-service.
package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config menyimpan seluruh parameter operasional API Gateway OmniFlow.
type Config struct {
	ServiceName        string
	Environment        string
	Port               string
	LogLevel           string
	ReadTimeout        time.Duration
	WriteTimeout       time.Duration
	IdleTimeout        time.Duration
	JWTAccessSecret    string
	RateLimitRPS       float64
	RateLimitBurst     int
	CORSAllowedOrigins []string

	// Downstream Microservice Base URLs
	AuthServiceURL      string
	InventoryServiceURL string
	OrderServiceURL     string
	PaymentServiceURL   string
	AnalyticsServiceURL string
}

// Load membaca konfigurasi dari environment variable dengan nilai default yang aman untuk development.
func Load() Config {
	return Config{
		ServiceName:         getEnv("SERVICE_NAME", "gateway-service"),
		Environment:         getEnv("APP_ENV", "development"),
		Port:                getEnv("GATEWAY_SERVICE_PORT", "8080"),
		LogLevel:            getEnv("LOG_LEVEL", "info"),
		ReadTimeout:         getDurationEnv("GATEWAY_READ_TIMEOUT", 15*time.Second),
		WriteTimeout:        getDurationEnv("GATEWAY_WRITE_TIMEOUT", 30*time.Second),
		IdleTimeout:         getDurationEnv("GATEWAY_IDLE_TIMEOUT", 60*time.Second),
		JWTAccessSecret:     getEnv("JWT_ACCESS_SECRET", "change_me_in_production_access_secret_key_32b"),
		RateLimitRPS:        getFloatEnv("GATEWAY_RATE_LIMIT_RPS", 50.0),
		RateLimitBurst:      getIntEnv("GATEWAY_RATE_LIMIT_BURST", 100),
		CORSAllowedOrigins:  getSliceEnv("GATEWAY_CORS_ORIGINS", []string{"http://localhost:3000", "http://127.0.0.1:3000"}),
		AuthServiceURL:      getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
		InventoryServiceURL: getEnv("INVENTORY_SERVICE_URL", "http://localhost:8082"),
		OrderServiceURL:     getEnv("ORDER_SERVICE_URL", "http://localhost:8083"),
		PaymentServiceURL:   getEnv("PAYMENT_SERVICE_URL", "http://localhost:8084"),
		AnalyticsServiceURL: getEnv("ANALYTICS_SERVICE_URL", "http://localhost:8085"),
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

func getFloatEnv(key string, fallback float64) float64 {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		if parsed, err := strconv.ParseFloat(val, 64); err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		if parsed, err := time.ParseDuration(val); err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}

func getSliceEnv(key string, fallback []string) []string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		parts := strings.Split(val, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return fallback
}
