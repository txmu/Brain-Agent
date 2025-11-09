package handler

import (
	"brain-agent/internal/service"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
)

// PlaybookHandler handles HTTP requests for playbook operations.
type PlaybookHandler struct {
	service *service.PlaybookService
	logger  *slog.Logger
}

// NewPlaybookHandler creates a new PlaybookHandler.
func NewPlaybookHandler(svc *service.PlaybookService, logger *slog.Logger) *PlaybookHandler {
	return &PlaybookHandler{
		service: svc,
		logger:  logger,
	}
}

// RegisterRoutes registers the playbook-related routes to the given mux.
func (h *PlaybookHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/playbooks", h.handleListPlaybooks)
	// This will handle /api/playbooks/{id}/execute
	mux.HandleFunc("/api/playbooks/", h.handleExecutePlaybook)
}

// handleListPlaybooks is the HTTP handler for listing available playbooks.
func (h *PlaybookHandler) handleListPlaybooks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	playbooks, err := h.service.ListPlaybooks()
	if err != nil {
		h.logger.Error("failed to list playbooks", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(playbooks); err != nil {
		h.logger.Error("failed to encode playbook list response", "error", err)
	}
}

// handleExecutePlaybook is the HTTP handler for executing a playbook.
func (h *PlaybookHandler) handleExecutePlaybook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract playbook ID from URL path: /api/playbooks/{id}/execute
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[2] == "" || parts[3] != "execute" {
		http.Error(w, "Bad Request: Invalid URL format. Expected /api/playbooks/{id}/execute", http.StatusBadRequest)
		return
	}
	playbookID := parts[2]
	
	result, err := h.service.ExecutePlaybook(r.Context(), playbookID)
	if err != nil {
		// This covers errors like "not found" or "invalid id format"
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		h.logger.Error("failed to encode playbook execution response", "error", err)
	}
}
