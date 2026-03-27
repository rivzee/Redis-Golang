package handlers

import (
	"net/http"

	"redis-golang/internal/services"
)

// HealthHandler handles GET /health.
type HealthHandler struct {
	svc services.HealthService
}

// NewHealthHandler constructs a HealthHandler with the given service.
func NewHealthHandler(svc services.HealthService) *HealthHandler {
	return &HealthHandler{svc: svc}
}

// Health checks the liveness of Redis and returns an appropriate status.
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	status := map[string]string{"redis": "ok"}

	if err := h.svc.CheckRedis(r.Context()); err != nil {
		status["redis"] = "unreachable"
		respondJSON(w, http.StatusServiceUnavailable, map[string]interface{}{
			"success": false,
			"status":  status,
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"status":  status,
	})
}
