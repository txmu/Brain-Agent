package handler

import (
	"brain-agent/internal/events"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
)

// A regex to validate subject names. NATS subjects are alphanumeric and can contain dots.
// We disallow subjects starting with '$' as those are reserved for NATS system events.
var subjectValidator = regexp.MustCompile(`^[a-zA-Z0-9\.]+$`)

// EventHandler handles HTTP requests related to the event bus.
type EventHandler struct {
	eventBus *events.EventBus
	logger   *slog.Logger
}

// NewEventHandler creates a new EventHandler.
func NewEventHandler(bus *events.EventBus, logger *slog.Logger) *EventHandler {
	return &EventHandler{
		eventBus: bus,
		logger:   logger,
	}
}

// RegisterRoutes registers the event-related routes to the given mux.
func (h *EventHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/events/publish/", h.handlePublishEvent)
}

// handlePublishEvent handles requests to publish a new event.
func (h *EventHandler) handlePublishEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Extract subject from URL path: /api/events/publish/{subject}
	subject := strings.TrimPrefix(r.URL.Path, "/api/events/publish/")
	if subject == "" {
		http.Error(w, "Bad Request: Subject cannot be empty", http.StatusBadRequest)
		return
	}

	// 2. Validate subject for security and correctness.
	if !subjectValidator.MatchString(subject) {
		http.Error(w, fmt.Sprintf("Bad Request: Invalid subject name '%s'. Subjects must be alphanumeric and contain only dots.", subject), http.StatusBadRequest)
		return
	}
	// Prevent publishing to NATS system subjects.
	if strings.HasPrefix(subject, "$") {
		http.Error(w, "Bad Request: Publishing to system subjects (starting with '$') is not allowed.", http.StatusBadRequest)
		return
	}

	// 3. Read and validate the request body (the event payload).
	// We limit the size of the payload to prevent abuse (e.g., 1MB).
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		if err.Error() == "http: request body too large" {
			http.Error(w, "Request Entity Too Large: payload cannot exceed 1MB", http.StatusRequestEntityTooLarge)
		} else {
			h.logger.Error("failed to read request body", "error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}

	// Ensure the payload is not empty and is valid JSON.
	if len(payload) == 0 {
		http.Error(w, "Bad Request: Event payload cannot be empty", http.StatusBadRequest)
		return
	}
	if !json.Valid(payload) {
		http.Error(w, "Bad Request: Payload must be valid JSON", http.StatusBadRequest)
		return
	}

	// 4. Publish the event.
	if err := h.eventBus.Publish(subject, payload); err != nil {
		h.logger.Error("failed to publish event via API", "subject", subject, "error", err)
		http.Error(w, "Internal Server Error: Could not publish event", http.StatusInternalServerError)
		return
	}

	// 5. Respond with success.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted) // 202 Accepted is a good status code for async operations.
	response := map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Event published to subject '%s'", subject),
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("failed to encode publish event response", "error", err)
	}
	
	h.logger.Info("event published via API", "subject", subject)
}
