package handlers

import (
	"encoding/json"
	"net/http"
)

// APIResponse is the standard JSON envelope for all API responses.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// respondJSON serialises v as JSON and writes it with the given status code.
func respondJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// respondSuccess writes a successful API response.
func respondSuccess(w http.ResponseWriter, status int, data interface{}, message string) {
	respondJSON(w, status, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// respondError writes an error API response.
func respondError(w http.ResponseWriter, status int, errMsg string) {
	respondJSON(w, status, APIResponse{
		Success: false,
		Error:   errMsg,
	})
}
