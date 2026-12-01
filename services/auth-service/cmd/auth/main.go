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
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/database"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/events"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/handler"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/service"
)

func main() {
	cfg := config.Load()

	log := logger.New(logger.Config{
		ServiceName: cfg.ServiceName,
		Environment: cfg.Environment,
		Level:       cfg.LogLevel,
		Format:      "json",
	})

	migrator := database.NewMigrator("migrations")
	applied, err := migrator.ValidateSQLFiles()
	if err != nil {
		log.Error("database migration validation failed", "error", err)
		os.Exit(1)
	}
	log.Info("database migrations verified", "count", len(applied))

	repo := repository.NewMemoryAuthRepository()
	sessions := repository.NewMemorySessionStore()
	publisher := events.NewBrokerEventPublisher(cfg.RabbitMQURL)
	authSvc := service.NewAuthService(cfg, repo, sessions).WithEventPublisher(publisher)
	authHandler := handler.NewAuthHandler(authSvc)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		resp := commondto.NewSuccessResponse("auth-service is healthy", map[string]any{
			"service":    cfg.ServiceName,
			"status":     "UP",
			"migrations": len(migrator.AppliedMigrations()),
		}, r.Header.Get("X-Request-ID"))
		_ = commondto.WriteJSON(w, http.StatusOK, resp)
	})

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		resp := commondto.NewSuccessResponse("auth-service is ready", map[string]any{
			"service":          cfg.ServiceName,
			"redis":            cfg.RedisAddr,
			"exchange":         events.DefaultExchangeName,
			"events_published": len(publisher.PublishedMessages()),
		}, r.Header.Get("X-Request-ID"))
		_ = commondto.WriteJSON(w, http.StatusOK, resp)
	})

	authHandler.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      log.HTTPMiddleware(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("starting OmniFlow Auth Service", "port", cfg.Port, "env", cfg.Environment)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("auth server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("shutting down auth-service gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
