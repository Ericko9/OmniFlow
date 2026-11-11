// Package logger menyediakan structured logging terpusat berbasis log/slog
// untuk seluruh microservice OmniFlow dengan propagasi otomatis request_id,
// tenant_id, dan user_id melalui context.Context.
package logger

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

type contextKey string

const (
	// RequestIDKey adalah kunci context untuk menyimpan ID trace per request.
	RequestIDKey contextKey = "request_id"
	// TenantIDKey adalah kunci context untuk menyimpan ID organisasi/tenant aktif.
	TenantIDKey contextKey = "tenant_id"
	// UserIDKey adalah kunci context untuk menyimpan ID user yang terautentikasi.
	UserIDKey contextKey = "user_id"
)

// Config mendefinisikan konfigurasi inisialisasi logger per microservice.
type Config struct {
	ServiceName string
	Environment string
	Level       string
	Format      string // "json" (default) atau "text"
	Output      io.Writer
}

// Logger membungkus *slog.Logger dengan metadata layanan.
type Logger struct {
	*slog.Logger
	serviceName string
}

// New menginisialisasi instance Logger baru berdasarkan Config.
func New(cfg Config) *Logger {
	out := cfg.Output
	if out == nil {
		out = os.Stdout
	}

	level := parseLevel(cfg.Level)
	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: level == slog.LevelDebug,
	}

	var handler slog.Handler
	if strings.EqualFold(cfg.Format, "text") {
		handler = slog.NewTextHandler(out, opts)
	} else {
		handler = slog.NewJSONHandler(out, opts)
	}

	service := cfg.ServiceName
	if service == "" {
		service = "omniflow-service"
	}

	env := cfg.Environment
	if env == "" {
		env = "development"
	}

	base := slog.New(handler).With(
		slog.String("service", service),
		slog.String("env", env),
	)

	return &Logger{
		Logger:      base,
		serviceName: service,
	}
}

// WithContext mengekstrak korelasi metadata (request_id, tenant_id, user_id) dari context.
func (l *Logger) WithContext(ctx context.Context) *slog.Logger {
	if ctx == nil {
		return l.Logger
	}
	var attrs []any
	if reqID, ok := ctx.Value(RequestIDKey).(string); ok && reqID != "" {
		attrs = append(attrs, slog.String("request_id", reqID))
	}
	if tenantID, ok := ctx.Value(TenantIDKey).(string); ok && tenantID != "" {
		attrs = append(attrs, slog.String("tenant_id", tenantID))
	}
	if userID, ok := ctx.Value(UserIDKey).(string); ok && userID != "" {
		attrs = append(attrs, slog.String("user_id", userID))
	}
	if len(attrs) == 0 {
		return l.Logger
	}
	return l.Logger.With(attrs...)
}

// WithRequestID menyisipkan request_id ke dalam context.Context.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestIDKey, requestID)
}

// WithTenantID menyisipkan tenant_id ke dalam context.Context.
func WithTenantID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, TenantIDKey, tenantID)
}

// WithUserID menyisipkan user_id ke dalam context.Context.
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, UserIDKey, userID)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// HTTPMiddleware mencatat setiap HTTP request masuk beserta durasi dan status code.
func (l *Logger) HTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqID := r.Header.Get("X-Request-ID")
		ctx := r.Context()
		if reqID != "" {
			ctx = WithRequestID(ctx, reqID)
			w.Header().Set("X-Request-ID", reqID)
		}

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r.WithContext(ctx))

		l.WithContext(ctx).Info("http_request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rec.status),
			slog.Int("bytes", rec.bytes),
			slog.Duration("latency", time.Since(start)),
		)
	})
}

func parseLevel(lvl string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(lvl)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
