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
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/events"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/handler"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/service"
)

func main() {
	cfg := config.Load()

	log := logger.New(logger.Config{
		ServiceName: cfg.ServiceName,
		Environment: cfg.Environment,
		Level:       cfg.LogLevel,
		Format:      "json",
	})

	repo := repository.NewMemoryInventoryRepository()
	invSvc := service.NewInventoryService(cfg, repo)
	sagaCoordinator := events.NewSagaEventCoordinator(invSvc)
	invHandler := handler.NewInventoryHandler(invSvc)

	mux := http.NewServeMux()
	invHandler.RegisterRoutes(mux)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		resp := commondto.NewSuccessResponse("inventory-service is healthy", map[string]any{
			"service": cfg.ServiceName,
			"status":  "UP",
		}, r.Header.Get("X-Request-ID"))
		_ = commondto.WriteJSON(w, http.StatusOK, resp)
	})

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		resp := commondto.NewSuccessResponse("inventory-service is ready", map[string]any{
			"service":             cfg.ServiceName,
			"redis":               cfg.RedisAddr,
			"saga_queue":          events.QueueName,
			"saga_events_emitted": len(sagaCoordinator.PublishedEvents()),
			"low_stock_threshold": cfg.DefaultLowStockThreshold,
		}, r.Header.Get("X-Request-ID"))
		_ = commondto.WriteJSON(w, http.StatusOK, resp)
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      log.HTTPMiddleware(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("starting OmniFlow Inventory & Catalog Service", "port", cfg.Port, "env", cfg.Environment)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("inventory server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("shutting down inventory-service gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
