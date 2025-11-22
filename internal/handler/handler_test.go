// ABOUTME: Tests for HTTP handlers ensuring proper responses and behavior
// ABOUTME: Validates status codes, content types, and response bodies

package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vezzalinistefano/blog/internal/logger"
	"github.com/vezzalinistefano/blog/internal/template"
)

func TestHandler_Health(t *testing.T) {
	l := logger.NewDevelopment()
	renderer := template.NewTestRenderer(map[string]string{})
	h := New(l, renderer)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	h.Health(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Health() status = %v, want %v", w.Code, http.StatusOK)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Health() Content-Type = %v, want %v", contentType, "application/json")
	}

	expectedBody := `{"status":"ok"}`
	if strings.TrimSpace(w.Body.String()) != expectedBody {
		t.Errorf("Health() body = %v, want %v", w.Body.String(), expectedBody)
	}
}

func TestHandler_Home(t *testing.T) {
	tests := []struct {
		name           string
		path           string
		expectedStatus int
		expectedType   string
		shouldContain  string
	}{
		{
			name:           "home page",
			path:           "/",
			expectedStatus: http.StatusOK,
			expectedType:   "text/html",
			shouldContain:  "ZZave Blog",
		},
		{
			name:           "not found",
			path:           "/nonexistent",
			expectedStatus: http.StatusNotFound,
			expectedType:   "",
			shouldContain:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := logger.NewDevelopment()
			testTemplates := map[string]string{
				"base.html": `<!DOCTYPE html><html><head><title>{{.Title}}</title></head><body>{{template "content" .}}</body></html>`,
				"home.html": `{{define "content"}}<h1>Welcome to {{.PageTitle}}</h1>{{end}}`,
			}
			renderer := template.NewTestRenderer(testTemplates)
			h := New(l, renderer)
			req := httptest.NewRequest("GET", tt.path, nil)
			w := httptest.NewRecorder()

			h.Home(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Home() status = %v, want %v", w.Code, tt.expectedStatus)
			}

			if tt.expectedType != "" {
				contentType := w.Header().Get("Content-Type")
				if contentType != tt.expectedType {
					t.Errorf("Home() Content-Type = %v, want %v", contentType, tt.expectedType)
				}
			}

			if tt.shouldContain != "" && !strings.Contains(w.Body.String(), tt.shouldContain) {
				t.Errorf("Home() body should contain %v", tt.shouldContain)
			}
		})
	}
}
