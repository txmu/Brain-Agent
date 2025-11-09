package server

import (
	"brain-agent/internal/config"
	"brain-agent/internal/events"
	"brain-agent/internal/handler"
	"brain-agent/internal/middleware"
	"brain-agent/internal/service"
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Server represents the HTTP server for the Brain Agent.
type Server struct {
	httpServer *http.Server
	config     *config.Config
	logger     *slog.Logger
}

// NewServer creates and configures a new Server instance, wiring up all services and handlers.
func NewServer(cfg *config.Config, logger *slog.Logger, bus *events.EventBus) *Server {
	router := http.NewServeMux()
	apiMux := http.NewServeMux()

	// --- Module Registration ---
	
	// 1. System Module (Always Enabled)
	systemService := service.NewSystemService()
	systemHandler := handler.NewSystemHandler(systemService, logger)
	systemHandler.RegisterRoutes(apiMux)
	logger.Info("system module enabled")

	// 2. Playbooks Module
	if cfg.Playbooks.Enabled {
		playbookService, err := service.NewPlaybookService(cfg.Playbooks.Directory, logger)
		if err != nil {
			logger.Error("failed to initialize playbook service, feature will be disabled", "error", err)
		} else {
			playbookHandler := handler.NewPlaybookHandler(playbookService, logger)
			playbookHandler.RegisterRoutes(apiMux)
			logger.Info("playbooks module enabled", "directory", cfg.Playbooks.Directory)
		}
	} else {
		logger.Info("playbooks module is disabled in config")
	}

	// 3. PVE Module
	if cfg.PVE.Enabled {
		if cfg.PVE.APIURL == "" || cfg.PVE.APITokenID == "" || cfg.PVE.APITokenSecret == "" {
			logger.Error("PVE module is enabled but required configuration is missing. Feature will be disabled.")
		} else {
			pveService, err := service.NewPVEService(&cfg.PVE, logger, bus)
			if err != nil {
				logger.Error("failed to initialize PVE service, feature will be disabled", "error", err)
			} else {
				pveHandler := handler.NewPVEHandler(pveService, logger)
				pveHandler.RegisterRoutes(apiMux)
				logger.Info("PVE module enabled")
			}
		}
	} else {
		logger.Info("PVE module is disabled in config")
	}

	// 4. OpenWrt Module
	if cfg.OpenWrt.Enabled {
		if cfg.OpenWrt.APIURL == "" || cfg.OpenWrt.Username == "" {
			logger.Error("OpenWrt module is enabled but required configuration is missing. Feature will be disabled.")
		} else {
			openwrtService, err := service.NewOpenWrtService(&cfg.OpenWrt, logger)
			if err != nil {
				logger.Error("failed to initialize OpenWrt service, feature will be disabled", "error", err)
			} else {
				openwrtHandler := handler.NewOpenWrtHandler(openwrtService, logger)
				openwrtHandler.RegisterRoutes(apiMux)
				logger.Info("OpenWrt module enabled")
			}
		}
	} else {
		logger.Info("OpenWrt module is disabled in config")
	}

	// 5. Event Publishing Module [NEW]
	// This module is only enabled if the NATS event bus itself is enabled.
	if bus != nil {
		eventHandler := handler.NewEventHandler(bus, logger)
		eventHandler.RegisterRoutes(apiMux)
		logger.Info("event publishing API module enabled")
	}

	// --- Middleware and Server Setup ---
	
	router.Handle("/api/", middleware.APIKeyAuth(cfg.Server.APIKey)(apiMux))
	handler := middleware.CORS(cfg.Server.CORSAllowedOrigin)(router)

	httpServer := &http.Server{
		Addr:         cfg.Server.ListenAddress,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	s := &Server{
		httpServer: httpServer,
		config:     cfg,
		logger:     logger,
	}
	
	logger.Info("server setup complete, all modules registered")
	return s
}

// Start begins listening for HTTP requests in a separate goroutine.
func (s *Server) Start() {
	s.logger.Info("Brain Agent server starting", "address", s.config.Server.ListenAddress)
	err := s.httpServer.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		s.logger.Error("server failed to start or stopped unexpectedly", "error", err)
	}
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down server gracefully")
	return s.httpServer.Shutdown(ctx)
}
