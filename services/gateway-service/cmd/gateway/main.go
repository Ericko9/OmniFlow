package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/packages/logger"
	"github.com/Ericko9/OmniFlow/services/gateway-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/gateway-service/internal/middleware"
	"github.com/Ericko9/OmniFlow/services/gateway-service/internal/proxy"
)

func main() {
	cfg := config.Load()

	log := logger.New(logger.Config{
		ServiceName: cfg.ServiceName,
		Environment: cfg.Environment,
		Level:       cfg.LogLevel,
		Format:      "json",
	})

	proxyRouter, err := proxy.NewRouter(cfg, log)
	if err != nil {
		log.Error("failed to initialize reverse proxy router", "error", err)
		os.Exit(1)
	}

	rateLimiter := middleware.NewTokenBucketLimiter(cfg.RateLimitRPS, cfg.RateLimitBurst)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		resp := commondto.NewSuccessResponse("gateway-service is healthy", map[string]string{
			"service": cfg.ServiceName,
			"status":  "UP",
			"env":     cfg.Environment,
		}, r.Header.Get("X-Request-ID"))
		_ = commondto.WriteJSON(w, http.StatusOK, resp)
	})

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		resp := commondto.NewSuccessResponse("gateway-service is ready to accept traffic", map[string]any{
			"service": cfg.ServiceName,
			"upstreams": map[string]string{
				"auth":      cfg.AuthServiceURL,
				"inventory": cfg.InventoryServiceURL,
				"order":     cfg.OrderServiceURL,
				"payment":   cfg.PaymentServiceURL,
				"analytics": cfg.AnalyticsServiceURL,
			},
		}, r.Header.Get("X-Request-ID"))
		_ = commondto.WriteJSON(w, http.StatusOK, resp)
	})

	// Register downstream microservice reverse proxies
	proxyRouter.Register(mux)

	// Compose full API Gateway middleware chain:
	// RequestID & Recovery -> Structured Logger -> CORS -> RateLimiter -> JWTPreAuth -> Mux
	var handler http.Handler = mux
	handler = middleware.JWTPreAuth(cfg.JWTAccessSecret, middleware.DefaultPublicPaths)(handler)
	handler = rateLimiter.Middleware(handler)
	handler = middleware.CORS(cfg.CORSAllowedOrigins)(handler)
	handler = log.HTTPMiddleware(handler)
	handler = middleware.RequestIDAndRecovery(log)(handler)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	go func() {
		log.Info("starting OmniFlow API Gateway",
			"port", cfg.Port,
			"env", cfg.Environment,
			"rate_limit_rps", cfg.RateLimitRPS,
			"rate_limit_burst", cfg.RateLimitBurst,
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("gateway server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("shutting down gateway-service gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("graceful shutdown failed", "error", err)
	}
	log.Info("gateway-service stopped")
}
