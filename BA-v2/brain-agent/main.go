package main

import (
	"brain-agent/internal/config"
	"brain-agent/internal/events"
	"brain-agent/internal/server"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	// 1. Initialize the Event Bus if enabled in the config.
	var eventBus *events.EventBus
	if cfg.NATS.Enabled {
		bus, err := events.NewEventBus(&cfg.NATS, logger)
		if err != nil {
			logger.Error("failed to initialize event bus", "error", err)
			os.Exit(1)
		}
		eventBus = bus
	}

	// 2. Create the server, passing the (potentially nil) event bus instance.
	srv := server.NewServer(cfg, logger, eventBus)

	// 3. Start the server in a goroutine.
	go srv.Start()

	// 4. Wait for shutdown signals.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutdown signal received, starting graceful shutdown")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server forced to shutdown", "error", err)
	}
	
	// 5. Gracefully shut down the event bus.
	if eventBus != nil {
		eventBus.Shutdown()
	}

	logger.Info("server exited properly")
}
