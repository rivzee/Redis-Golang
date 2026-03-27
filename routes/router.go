package routes

import (
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
	"redis-golang/internal/handlers"
	"redis-golang/internal/middleware"
	"redis-golang/internal/tracker"
)

// Dependencies bundles all handler and middleware dependencies needed to build the router.
type Dependencies struct {
	Logger          *zap.Logger
	UserHandler     *handlers.UserHandler
	HealthHandler   *handlers.HealthHandler
	TrackingHandler *handlers.TrackingHandler
	Tracker         *tracker.Tracker
}

// NewRouter creates and configures the chi router with all routes and middleware.
func NewRouter(deps Dependencies) *chi.Mux {
	r := chi.NewRouter()

	// --- Global middleware stack ---
	r.Use(chiMiddleware.RealIP)
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer(deps.Logger))
	r.Use(middleware.Logger(deps.Logger))
	r.Use(deps.Tracker.Handle)

	// --- Routes ---
	r.Get("/health", deps.HealthHandler.Health)

	r.Route("/users", func(r chi.Router) {
		r.Post("/", deps.UserHandler.CreateUser)
		r.Get("/", deps.UserHandler.GetAllUsers)
		r.Get("/{id}", deps.UserHandler.GetUserByID)
		r.Delete("/{id}", deps.UserHandler.DeleteUser)
	})

	r.Route("/tracking", func(r chi.Router) {
		r.Get("/logs", deps.TrackingHandler.GetLogs)
	})

	return r
}
