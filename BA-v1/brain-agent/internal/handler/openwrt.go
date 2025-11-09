package handler

import (
	"brain-agent/internal/service"
	"encoding/json"
	"log/slog"
	"net/http"
)

// OpenWrtHandler handles HTTP requests for OpenWrt operations.
type OpenWrtHandler struct {
	service *service.OpenWrtService
	logger  *slog.Logger
}

// NewOpenWrtHandler creates a new OpenWrtHandler.
func NewOpenWrtHandler(svc *service.OpenWrtService, logger *slog.Logger) *OpenWrtHandler {
	return &OpenWrtHandler{
		service: svc,
		logger:  logger,
	}
}

// RegisterRoutes registers the OpenWrt-related routes to the given mux.
func (h *OpenWrtHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/openwrt/status", h.handleGetStatus)
	mux.HandleFunc("/api/openwrt/dhcp-leases", h.handleGetDHCPLeases)
	mux.HandleFunc("/api/openwrt/reboot", h.handleReboot)
}

func (h *OpenWrtHandler) handleGetStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	status, err := h.service.GetStatus(r.Context())
	if err != nil {
		h.logger.Error("failed to get openwrt status", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func (h *OpenWrtHandler) handleGetDHCPLeases(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	leases, err := h.service.GetDHCPLeases(r.Context())
	if err != nil {
		h.logger.Error("failed to get openwrt dhcp leases", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(leases)
}

func (h *OpenWrtHandler) handleReboot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := h.service.RebootDevice(r.Context()); err != nil {
		h.logger.Error("failed to issue openwrt reboot command", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Reboot command issued successfully.",
	})
}
