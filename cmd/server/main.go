package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"redis-golang/internal/config"
	"redis-golang/internal/handlers"
	"redis-golang/internal/repository"
	"redis-golang/internal/services"
	"redis-golang/internal/tracker"
	redisclient "redis-golang/pkg/redis"
	"redis-golang/routes"
)

func main() {
	// -------------------------------------------------------------------------
	// Configuration
	// -------------------------------------------------------------------------
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// -------------------------------------------------------------------------
	// Logger
	// -------------------------------------------------------------------------
	var logger *zap.Logger
	if cfg.App.Env == "production" {
		logger, _ = zap.NewProduction()
	} else {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync() //nolint:errcheck

	// -------------------------------------------------------------------------
	// Redis client
	// -------------------------------------------------------------------------
	redisClient, err := redisclient.NewClient(cfg.Redis)
	if err != nil {
		logger.Fatal("failed to connect to redis", zap.Error(err))
	}
	defer redisClient.Close()

	logger.Info("redis connected", zap.String("addr", cfg.Redis.Addr()))

	// -------------------------------------------------------------------------
	// Repositories
	// -------------------------------------------------------------------------
	userRepo := repository.NewUserRepository(redisClient)
	trackingRepo := repository.NewTrackingRepository(redisClient)

	// -------------------------------------------------------------------------
	// Services
	// -------------------------------------------------------------------------
	userSvc := services.NewUserService(userRepo)
	trackingSvc := services.NewTrackingService(trackingRepo)
	healthSvc := services.NewHealthService(redisClient)

	// -------------------------------------------------------------------------
	// Handlers
	// -------------------------------------------------------------------------
	userHandler := handlers.NewUserHandler(userSvc)
	healthHandler := handlers.NewHealthHandler(healthSvc)
	trackingHandler := handlers.NewTrackingHandler(trackingSvc)

	// -------------------------------------------------------------------------
	// Tracker middleware
	// -------------------------------------------------------------------------
	requestTracker := tracker.New(trackingSvc, logger)

	// -------------------------------------------------------------------------
	// Router
	// -------------------------------------------------------------------------
	router := routes.NewRouter(routes.Dependencies{
		Logger:          logger,
		UserHandler:     userHandler,
		HealthHandler:   healthHandler,
		TrackingHandler: trackingHandler,
		Tracker:         requestTracker,
	})

	// -------------------------------------------------------------------------
	// HTTP Server
	// -------------------------------------------------------------------------
	srv := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in background goroutine.
	go func() {
		logger.Info("server starting",
			zap.String("port", cfg.App.Port),
			zap.String("env", cfg.App.Env),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	// -------------------------------------------------------------------------
	// Graceful shutdown
	// -------------------------------------------------------------------------
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server forced to shutdown", zap.Error(err))
	}

	logger.Info("server exited")
}
