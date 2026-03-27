package tracker

import (
	"context"
	"net/http"
	"time"

	"go.uber.org/zap"
	"redis-golang/internal/middleware"
	"redis-golang/internal/models"
	"redis-golang/internal/services"
)

// Tracker middleware records HTTP request metrics into Redis.
type Tracker struct {
	svc    services.TrackingService
	logger *zap.Logger
}

// New constructs a Tracker middleware.
func New(svc services.TrackingService, logger *zap.Logger) *Tracker {
	return &Tracker{svc: svc, logger: logger}
}

// Handle returns an http.Handler middleware that records tracking data.
func (t *Tracker) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r)

		duration := time.Since(start).Milliseconds()

		log := &models.TrackingLog{
			RequestID:  middleware.GetRequestID(r.Context()),
			Endpoint:   r.URL.Path,
			Method:     r.Method,
			StatusCode: rw.statusCode,
			DurationMS: duration,
			Timestamp:  time.Now().UTC(),
			UserAgent:  r.UserAgent(),
			RemoteAddr: r.RemoteAddr,
		}

		// Record asynchronously to avoid blocking the response.
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := t.svc.Record(ctx, log); err != nil {
				t.logger.Warn("failed to record tracking log", zap.Error(err))
			}
		}()
	})
}

// responseWriter wraps http.ResponseWriter to capture the written status code.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
