// ABOUTME: Tests for HTTP handlers ensuring proper responses and behavior
// ABOUTME: Validates status codes, content types, and response bodies

package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vezzalinistefano/blog/internal/logger"
	"github.com/vezzalinistefano/blog/internal/post"
	"github.com/vezzalinistefano/blog/internal/template"
)

func TestHandler_Health(t *testing.T) {
	l := logger.NewDevelopment()
	renderer := template.NewTestRenderer(map[string]string{})
	mockRepo := &MockPostRepository{}
	h := New(l, renderer, mockRepo)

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
				"home.html": `{{define "content"}}<h1>Welcome to ZZave Blog</h1>{{end}}`,
			}
			renderer := template.NewTestRenderer(testTemplates)
			mockRepo := &MockPostRepository{}
			h := New(l, renderer, mockRepo)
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

func TestHandler_Posts(t *testing.T) {
	l := logger.NewDevelopment()
	testTemplates := map[string]string{
		"base.html": `<!DOCTYPE html><html><head><title>{{.Title}}</title></head><body>{{template "content" .}}</body></html>`,
		"posts.html": `{{define "content"}}<h1>Posts</h1><div>{{len .Data.Posts}} posts</div>{{end}}`,
	}
	renderer := template.NewTestRenderer(testTemplates)
	
	mockRepo := &MockPostRepository{
		posts: []*post.Post{
			{
				ID:          "test-post",
				Title:       "Test Post",
				Content:     "Test content",
				PublishedAt: time.Now(),
				Tags:        []string{"go", "test"},
			},
		},
	}
	
	h := New(l, renderer, mockRepo)
	
	req := httptest.NewRequest("GET", "/posts", nil)
	w := httptest.NewRecorder()
	
	h.Posts(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Posts() status = %v, want %v", w.Code, http.StatusOK)
	}
	
	if !strings.Contains(w.Body.String(), "1 posts") {
		t.Error("Posts() should show post count")
	}
}

// MockPostRepository implements post.Repository for testing
type MockPostRepository struct {
	posts []*post.Post
}

func (m *MockPostRepository) GetAll() ([]*post.Post, error) {
	return m.posts, nil
}

func (m *MockPostRepository) GetByID(id string) (*post.Post, error) {
	for _, p := range m.posts {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, nil
}

func (m *MockPostRepository) GetPublished() ([]*post.Post, error) {
	var published []*post.Post
	for _, p := range m.posts {
		if p.IsPublished() {
			published = append(published, p)
		}
	}
	return published, nil
}

func (m *MockPostRepository) GetByTags(tags []string) ([]*post.Post, error) {
	return m.GetPublished()
}
