package api

import (
	"crypto/subtle"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"go.uber.org/zap"

	"skills-manager/internal/api/handlers"
	"skills-manager/internal/api/middleware"
	"skills-manager/internal/config"
	"skills-manager/internal/database"
	"skills-manager/internal/scanner"
)

// Router wraps the HTTP router and its dependencies
type Router struct {
	*chi.Mux
	logger   *zap.Logger
	config   *config.Config
	db       *database.Database
	scanner  *scanner.Scanner
	metrics  *middleware.Metrics
	handlers map[string]interface{}
}

// NewRouter creates a new router with all routes configured
func NewRouter(cfg *config.Config, logger *zap.Logger, db *database.Database, scan *scanner.Scanner) *Router {
	r := chi.NewRouter()

	router := &Router{
		Mux:      r,
		logger:   logger,
		config:   cfg,
		db:       db,
		scanner:  scan,
		metrics:  middleware.NewMetrics(logger),
		handlers: make(map[string]interface{}),
	}

	router.setupMiddleware()
	router.setupRoutes()

	return router
}

// setupMiddleware configures middleware for the router
func (r *Router) setupMiddleware() {
	// Basic middleware
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	// CORS middleware - secure by default with configured origins
	allowedOrigins := r.config.CORS.AllowedOrigins
	if len(allowedOrigins) == 0 {
		// Fallback to localhost if not configured
		allowedOrigins = []string{"http://localhost:8765", "http://127.0.0.1:8765"}
	}

	// In production mode, warn if wildcard is used
	if r.config.Server.Mode == "release" {
		for _, origin := range allowedOrigins {
			if origin == "*" {
				r.logger.Warn("CORS wildcard origin detected in production mode - consider restricting allowed origins")
				break
			}
		}
	}

	corsOpts := cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-API-Key"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}
	r.Use(cors.Handler(corsOpts))

	// Rate limiting middleware (100 req/sec with burst of 10)
	rateLimiter := middleware.NewRateLimiter(100, 10, r.logger)
	// Start cleanup goroutine to prevent memory leaks
	rateLimiter.StartCleanup(5*time.Minute, 1*time.Hour)
	r.Use(rateLimiter.Middleware())

	// Metrics collection middleware
	r.Use(r.metrics.Middleware())

	// Content-Type middleware
	r.Use(chimiddleware.AllowContentType("application/json", "text/plain"))

	// Strip slashes middleware
	r.Use(chimiddleware.StripSlashes)

	// Compression middleware
	r.Use(chimiddleware.Compress(5))
}

// setupRoutes configures all routes
func (r *Router) setupRoutes() {
	// Create skills handler
	skillsHandler := handlers.NewSkillsHandler(r.db, r.scanner, r.logger)

	// Health check endpoint
	r.Get("/health", r.healthCheckHandler)

	// Metrics endpoint
	r.Get("/metrics", r.metrics.MetricsHandler())

	// API v1 routes
	r.Route("/api/v1", func(apiRouter chi.Router) {
		apiRouter.Use(requireAPIKey(r.config.API.Key))
		skillsHandler.Registration(apiRouter)
	})

	// Serve static files (web UI)
	r.Get("/*", r.serveWebUI)
}

// healthCheckHandler returns health status
func (r *Router) healthCheckHandler(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok","service":"skills-manager"}`))
}

// requireAPIKey enforces API key authentication based on X-API-Key header.
func requireAPIKey(apiKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Backward-compatible: if no key configured, do not enforce auth.
			if apiKey == "" {
				next.ServeHTTP(w, r)
				return
			}

			provided := r.Header.Get("X-API-Key")
			if subtle.ConstantTimeCompare([]byte(provided), []byte(apiKey)) != 1 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":"Unauthorized"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// serveWebUI serves the web UI static files
func (r *Router) serveWebUI(w http.ResponseWriter, req *http.Request) {
	// Serve the index.html from web/public
	http.ServeFile(w, req, "web/public/index.html")
}