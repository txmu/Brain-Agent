package server

import (
	"brain-agent/internal/config"
	"brain-agent/internal/handler"
	"brain-agent/internal/middleware"
	"brain-agent/internal/service"
	"context"
	"log/slog"
	"net/http"
	"time"
)

// Server represents the HTTP server for the Brain Agent.
// It holds all dependencies and manages the server lifecycle.
type Server struct {
	httpServer *http.Server
	config     *config.Config
	logger     *slog.Logger
}

// NewServer creates and configures a new Server instance, wiring up all services and handlers.
func NewServer(cfg *config.Config, logger *slog.Logger) *Server {
	router := http.NewServeMux()
	apiMux := http.NewServeMux()

	// --- Module Registration ---
	// The server will now conditionally register all available modules based on config.
	
	// 1. System Module (Always Enabled)
	// This is a core module providing basic stats for any host.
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
			logger.Error("PVE module is enabled but required configuration (api_url, api_token_id, api_token_secret) is missing. Feature will be disabled.")
		} else {
			pveService, err := service.NewPVEService(&cfg.PVE, logger)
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
			logger.Error("OpenWrt module is enabled but required configuration (api_url, username) is missing. Feature will be disabled.")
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

	// --- Middleware and Server Setup ---
	
	// The main router handles the /api/ prefix and applies authentication to the apiMux.
	router.Handle("/api/", middleware.APIKeyAuth(cfg.Server.APIKey)(apiMux))
	
	// The CORS middleware is applied to all requests handled by the main router.
	handler := middleware.CORS(cfg.Server.CORSAllowedOrigin)(router)

	// Create a production-ready http.Server with timeouts to prevent resource exhaustion.
	httpServer := &http.Server{
		Addr:         cfg.Server.ListenAddress,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,  // Protects against slow-loris attacks.
		WriteTimeout: 10 * time.Second, // Prevents slow clients from holding connections open.
		IdleTimeout:  120 * time.Second, // Allows for keep-alive connections.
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
// It's non-blocking. Any fatal start-up errors are logged.
func (s *Server) Start() {
	s.logger.Info("Brain Agent server starting", "address", s.config.Server.ListenAddress)
	err := s.httpServer.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		s.logger.Error("server failed to start or stopped unexpectedly", "error", err)
	}
}

// Shutdown gracefully stops the server, waiting for active connections to finish.
// It takes a context to allow for a timeout on the shutdown process.
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down server gracefully")
	return s.httpServer.Shutdown(ctx)
}
