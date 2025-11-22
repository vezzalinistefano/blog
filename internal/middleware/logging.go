// ABOUTME: Request logging middleware with timing and detailed request information
// ABOUTME: Provides debug-level logging for all HTTP requests with performance metrics

package middleware

import (
	"net/http"
	"time"

	"github.com/vezzalinistefano/blog/internal/logger"
)

// LoggingMiddleware wraps HTTP handlers to log request details at DEBUG level
func LoggingMiddleware(logger logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			
			// Create a response writer wrapper to capture status code
			wrapped := &responseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK, // Default status code
			}
			
			// Call the next handler
			next.ServeHTTP(wrapped, r)
			
			// Calculate duration
			duration := time.Since(start)
			
			// Log request details at DEBUG level
			logger.Debug("request completed",
				"method", r.Method,
				"path", r.URL.Path,
				"query", r.URL.RawQuery,
				"status", wrapped.statusCode,
				"duration_ms", duration.Milliseconds(),
				"duration", duration.String(),
				"user_agent", r.Header.Get("User-Agent"),
				"remote_addr", r.RemoteAddr,
				"content_length", r.ContentLength,
				"proto", r.Proto,
			)
		})
	}
}

// responseWriter wraps http.ResponseWriter to capture the status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code and calls the original WriteHeader
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Write calls the original Write method
func (rw *responseWriter) Write(b []byte) (int, error) {
	return rw.ResponseWriter.Write(b)
}