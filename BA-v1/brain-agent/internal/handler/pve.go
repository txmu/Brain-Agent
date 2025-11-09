package handler

import (
	"brain-agent/internal/service"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

// PVEHandler handles HTTP requests for Proxmox VE operations.
type PVEHandler struct {
	service *service.PVEService
	logger  *slog.Logger
}

// NewPVEHandler creates a new PVEHandler.
func NewPVEHandler(svc *service.PVEService, logger *slog.Logger) *PVEHandler {
	return &PVEHandler{
		service: svc,
		logger:  logger,
	}
}

// RegisterRoutes registers the PVE-related routes to the given mux.
func (h *PVEHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/pve/vms", h.handleGetVMs)
	// This will handle /api/pve/vms/{vmid}/{action}
	mux.HandleFunc("/api/pve/vms/", h.handleControlVM)
}

// handleGetVMs is the HTTP handler for listing all VMs and Containers.
func (h *PVEHandler) handleGetVMs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	vms, err := h.service.GetVMs(r.Context())
	if err != nil {
		h.logger.Error("failed to get PVE VMs", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(vms); err != nil {
		h.logger.Error("failed to encode PVE VM list response", "error", err)
	}
}

// handleControlVM is the HTTP handler for controlling a VM.
func (h *PVEHandler) handleControlVM(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract VMID and Action from URL path: /api/pve/vms/{vmid}/{action}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 5 || parts[3] == "" || parts[4] == "" {
		http.Error(w, "Bad Request: Invalid URL format. Expected /api/pve/vms/{vmid}/{action}", http.StatusBadRequest)
		return
	}

	vmidStr := parts[3]
	action := parts[4]

	vmid, err := strconv.Atoi(vmidStr)
	if err != nil {
		http.Error(w, "Bad Request: Invalid VMID, must be an integer", http.StatusBadRequest)
		return
	}

	message, err := h.service.ControlVM(r.Context(), vmid, action)
	if err != nil {
		h.logger.Error("failed to control PVE VM", "vmid", vmid, "action", action, "error", err)
		// We can return a more specific error code if needed, e.g., 404 for not found
		if strings.Contains(err.Error(), "could not find VM") {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Respond with a success message
	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"success": true,
		"message": message,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("failed to encode PVE control response", "error", err)
	}
}
