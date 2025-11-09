package handler

import (
	"brain-agent/internal/service"
	"encoding/json"
	"log/slog"
	"net/http"
)

// SystemHandler handles HTTP requests for system information and metrics.
type SystemHandler struct {
	service *service.SystemService
	logger  *slog.Logger
}

// NewSystemHandler creates a new SystemHandler.
func NewSystemHandler(svc *service.SystemService, logger *slog.Logger) *SystemHandler {
	return &SystemHandler{
		service: svc,
		logger:  logger,
	}
}

// RegisterRoutes registers the system-related routes to the given mux.
func (h *SystemHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/system-info", h.handleGetSystemInfo)
	mux.HandleFunc("/api/system-metrics", h.handleGetSystemMetrics)
}

// handleGetSystemInfo is the HTTP handler for getting static system information.
func (h *SystemHandler) handleGetSystemInfo(w http.ResponseWriter, r *http.Request) {
	info, err := h.service.GetSystemInfo(r.Context())
	if err != nil {
		h.logger.Error("failed to get system info", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(info); err != nil {
		h.logger.Error("failed to encode system info response", "error", err)
	}
}

// handleGetSystemMetrics is the HTTP handler for getting real-time system metrics.
func (h *SystemHandler) handleGetSystemMetrics(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.service.GetSystemMetrics(r.Context())
	if err != nil {
		h.logger.Error("failed to get system metrics", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(metrics); err != nil {
		h.logger.Error("failed to encode system metrics response", "error", err)
	}
}
