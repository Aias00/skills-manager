package middleware

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

// Metrics collects HTTP request metrics
type Metrics struct {
	totalRequests   int64
	successRequests int64
	errorRequests   int64
	lastUpdated     atomic.Int64
	logger          *zap.Logger
}

// NewMetrics creates a new metrics collector
func NewMetrics(logger *zap.Logger) *Metrics {
	m := &Metrics{
		logger: logger,
	}
	m.lastUpdated.Store(time.Now().UnixNano())
	return m
}

// Middleware returns chi.v5 compatible middleware function
func (m *Metrics) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Wrap the response writer to capture the status code
			rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			// Call the next handler
			next.ServeHTTP(rw, r)

			// Calculate duration
			duration := time.Since(start)

			// Update metrics
			atomic.AddInt64(&m.totalRequests, 1)
			if rw.statusCode >= 200 && rw.statusCode < 400 {
				atomic.AddInt64(&m.successRequests, 1)
			} else {
				atomic.AddInt64(&m.errorRequests, 1)
			}
			m.lastUpdated.Store(time.Now().UnixNano())

			// Log the request
			m.logger.Debug("Request metrics",
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
				zap.Int("status", rw.statusCode),
				zap.Duration("duration", duration),
			)
		})
	}
}

// GetStats returns the current metrics statistics
func (m *Metrics) GetStats() map[string]interface{} {
	total := atomic.LoadInt64(&m.totalRequests)
	success := atomic.LoadInt64(&m.successRequests)
	error := atomic.LoadInt64(&m.errorRequests)

	errorRate := 0.0
	if total > 0 {
		errorRate = float64(error) / float64(total) * 100
	}

	return map[string]interface{}{
		"total_requests":   total,
		"success_requests": success,
		"error_requests":   error,
		"error_rate":       errorRate,
		"last_updated":     time.Unix(0, m.lastUpdated.Load()).Format(time.RFC3339),
	}
}

// responseWriter wraps http.ResponseWriter to capture the status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// MetricsHandler returns a handler that serves metrics
func (m *Metrics) MetricsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		total := atomic.LoadInt64(&m.totalRequests)
		success := atomic.LoadInt64(&m.successRequests)
		errCount := atomic.LoadInt64(&m.errorRequests)
		errorRate := 0.0
		if total > 0 {
			errorRate = float64(errCount) / float64(total) * 100
		}

		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		w.WriteHeader(http.StatusOK)
		_, err := fmt.Fprintf(
			w,
			"# HELP http_requests_total Total number of HTTP requests\n"+
				"# TYPE http_requests_total counter\n"+
				"http_requests_total %d\n"+
				"# HELP http_requests_success_total Total number of successful HTTP requests\n"+
				"# TYPE http_requests_success_total counter\n"+
				"http_requests_success_total %d\n"+
				"# HELP http_requests_error_total Total number of failed HTTP requests\n"+
				"# TYPE http_requests_error_total counter\n"+
				"http_requests_error_total %d\n"+
				"# HELP http_requests_error_rate Percentage of failed HTTP requests\n"+
				"# TYPE http_requests_error_rate gauge\n"+
				"http_requests_error_rate %.2f\n"+
				"# HELP skills_total Total number of skills\n"+
				"# TYPE skills_total gauge\n"+
				"skills_total %d\n",
			total,
			success,
			errCount,
			errorRate,
			total,
		)
		if err != nil {
			m.logger.Error("Failed to write metrics", zap.Error(err))
		}
	}
}