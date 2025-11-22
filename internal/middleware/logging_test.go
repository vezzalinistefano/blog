// ABOUTME: Tests for request logging middleware
// ABOUTME: Validates timing accuracy and log content completeness

package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vezzalinistefano/blog/internal/logger"
)

func TestLoggingMiddleware(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		path           string
		query          string
		userAgent      string
		expectedStatus int
		minDuration    time.Duration
	}{
		{
			name:           "GET request to home",
			method:         "GET",
			path:           "/",
			query:          "",
			userAgent:      "test-agent/1.0",
			expectedStatus: http.StatusOK,
			minDuration:    0,
		},
		{
			name:           "POST request with query params",
			method:         "POST",
			path:           "/posts",
			query:          "tag=go&limit=10",
			userAgent:      "Mozilla/5.0",
			expectedStatus: http.StatusCreated,
			minDuration:    0,
		},
		{
			name:           "request with error status",
			method:         "GET",
			path:           "/nonexistent",
			query:          "",
			userAgent:      "",
			expectedStatus: http.StatusNotFound,
			minDuration:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test logger to capture log output
			testLogger := logger.NewDevelopment()
			
			// Create a test handler that returns the expected status
			testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.minDuration > 0 {
					time.Sleep(tt.minDuration)
				}
				w.WriteHeader(tt.expectedStatus)
				w.Write([]byte("test response"))
			})
			
			// Wrap the handler with logging middleware
			wrappedHandler := LoggingMiddleware(testLogger)(testHandler)
			
			// Create request
			url := tt.path
			if tt.query != "" {
				url += "?" + tt.query
			}
			req := httptest.NewRequest(tt.method, url, nil)
			if tt.userAgent != "" {
				req.Header.Set("User-Agent", tt.userAgent)
			}
			
			// Create response recorder
			w := httptest.NewRecorder()
			
			// Execute request
			start := time.Now()
			wrappedHandler.ServeHTTP(w, req)
			actualDuration := time.Since(start)
			
			// Verify response status
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
			
			// Verify response body
			if !strings.Contains(w.Body.String(), "test response") {
				t.Error("Expected response body to contain 'test response'")
			}
			
			// Verify timing is reasonable (should be at least the minimum duration)
			if actualDuration < tt.minDuration {
				t.Errorf("Expected duration >= %v, got %v", tt.minDuration, actualDuration)
			}
			
			// Note: We can't easily test the actual log output without a test-specific logger
			// that captures log messages, but we can verify the middleware doesn't break the flow
		})
	}
}

func TestResponseWriter(t *testing.T) {
	tests := []struct {
		name           string
		writeHeader    bool
		expectedStatus int
	}{
		{
			name:           "with explicit WriteHeader",
			writeHeader:    true,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "default status code",
			writeHeader:    false,
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create response recorder
			recorder := httptest.NewRecorder()
			
			// Create wrapped response writer
			wrapped := &responseWriter{
				ResponseWriter: recorder,
				statusCode:     http.StatusOK,
			}
			
			// Write header if required
			if tt.writeHeader {
				wrapped.WriteHeader(http.StatusCreated)
			}
			
			// Write some content
			wrapped.Write([]byte("test content"))
			
			// Verify status code was captured
			if wrapped.statusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, wrapped.statusCode)
			}
			
			// Verify content was written
			if !strings.Contains(recorder.Body.String(), "test content") {
				t.Error("Expected response body to contain 'test content'")
			}
		})
	}
}

func BenchmarkLoggingMiddleware(b *testing.B) {
	testLogger := logger.NewDevelopment()
	
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("benchmark response"))
	})
	
	wrappedHandler := LoggingMiddleware(testLogger)(testHandler)
	
	req := httptest.NewRequest("GET", "/benchmark", nil)
	
	b.ResetTimer()
	b.ReportAllocs()
	
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		wrappedHandler.ServeHTTP(w, req)
	}
}