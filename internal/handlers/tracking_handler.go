package handlers

import (
	"net/http"
	"strconv"

	"redis-golang/internal/services"
)

// TrackingHandler handles GET /tracking/logs.
type TrackingHandler struct {
	svc services.TrackingService
}

// NewTrackingHandler constructs a TrackingHandler.
func NewTrackingHandler(svc services.TrackingService) *TrackingHandler {
	return &TrackingHandler{svc: svc}
}

// GetLogs handles GET /tracking/logs?limit=N.
func (h *TrackingHandler) GetLogs(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit, err := strconv.ParseInt(limitStr, 10, 64)
	if err != nil || limit <= 0 {
		limit = 100
	}

	logs, err := h.svc.GetLogs(r.Context(), limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to retrieve tracking logs")
		return
	}

	respondSuccess(w, http.StatusOK, logs, "")
}
