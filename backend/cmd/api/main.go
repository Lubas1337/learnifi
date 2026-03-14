package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"lubax.net/internal/app"
	"lubax.net/internal/config"
	httpserver "lubax.net/internal/infrastructure/http"
	"lubax.net/internal/infrastructure/telemetry"
	"lubax.net/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load("config.yaml")
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.App.LogLevel, cfg.App.Env, os.Stdout)
	slog.SetDefault(log)

	logger.PrintBanner(os.Stdout, cfg.App.Name, cfg.App.Env, cfg.App.Port)

	otelShutdown, err := telemetry.Setup(ctx, cfg.OTEL.ServiceName, cfg.OTEL.Endpoint)
	if err != nil {
		return fmt.Errorf("setup telemetry: %w", err)
	}
	defer func() {
		_ = otelShutdown(context.Background())
	}()

	container, err := app.NewContainer(ctx, cfg, log)
	if err != nil {
		return fmt.Errorf("init container: %w", err)
	}
	defer container.Close()

	// Start notification consumer
	if err := container.NotificationContainer.Consumer.Start(ctx); err != nil {
		return fmt.Errorf("start notification consumer: %w", err)
	}

	router := httpserver.NewRouter(
		container.HealthHandler,
		container.AuthHandler,
		container.AIContainer.ChatHandler,
		container.NotificationContainer.NotificationHandler,
		container.NotificationContainer.WebhookHandler,
		container.NotificationContainer.DeviceHandler,
		container.StorageContainer.StorageHandler,
		container.TokenService,
		log,
	)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.App.Port),
		Handler:           router,
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      5 * time.Minute,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Info("server starting", "port", cfg.App.Port, "env", cfg.App.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "error", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down")

	container.NotificationContainer.Consumer.Stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}
