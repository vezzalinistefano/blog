// ABOUTME: Tests for HTTP handlers ensuring proper responses and behavior
// ABOUTME: Validates status codes, content types, and response bodies

package handler

import (
	"fmt"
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

func TestHandler_Post(t *testing.T) {
	tests := []struct {
		name           string
		path           string
		posts          []*post.Post
		expectedStatus int
		shouldContain  string
	}{
		{
			name: "valid published post",
			path: "/posts/test-post",
			posts: []*post.Post{
				{
					ID:          "test-post",
					Title:       "Test Post",
					Content:     "# Test Content\n\nThis is a test post.",
					Summary:     "A test post for testing",
					PublishedAt: time.Now().Add(-time.Hour), // Published 1 hour ago
					Tags:        []string{"test"},
					Author:      "Test Author",
				},
			},
			expectedStatus: http.StatusOK,
			shouldContain:  "Test Post",
		},
		{
			name:           "post not found",
			path:           "/posts/nonexistent",
			posts:          []*post.Post{},
			expectedStatus: http.StatusNotFound,
			shouldContain:  "",
		},
		{
			name: "unpublished post",
			path: "/posts/draft-post",
			posts: []*post.Post{
				{
					ID:          "draft-post",
					Title:       "Draft Post",
					Content:     "Draft content",
					PublishedAt: time.Now().Add(time.Hour), // Future publish date
				},
			},
			expectedStatus: http.StatusNotFound,
			shouldContain:  "",
		},
		{
			name:           "invalid path format",
			path:           "/posts/",
			posts:          []*post.Post{},
			expectedStatus: http.StatusNotFound,
			shouldContain:  "",
		},
		{
			name: "post with markdown content",
			path: "/posts/markdown-post",
			posts: []*post.Post{
				{
					ID:          "markdown-post",
					Title:       "Markdown Post",
					Content:     "## Subtitle\n\n**Bold text** and *italic text*.\n\n- List item 1\n- List item 2",
					PublishedAt: time.Now().Add(-time.Hour),
				},
			},
			expectedStatus: http.StatusOK,
			shouldContain:  "Markdown Post",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := logger.NewDevelopment()
			testTemplates := map[string]string{
				"base.html": `<!DOCTYPE html><html><head><title>{{.Title}}</title></head><body>{{template "content" .}}</body></html>`,
				"post.html": `{{define "content"}}<h1>{{.Data.Post.Title}}</h1><div>{{.Data.Post.RenderHTML}}</div>{{end}}`,
			}
			renderer := template.NewTestRenderer(testTemplates)
			
			mockRepo := &MockPostRepository{
				posts: tt.posts,
			}
			
			h := New(l, renderer, mockRepo)
			req := httptest.NewRequest("GET", tt.path, nil)
			w := httptest.NewRecorder()

			h.Post(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Post() status = %v, want %v", w.Code, tt.expectedStatus)
			}

			if tt.shouldContain != "" && !strings.Contains(w.Body.String(), tt.shouldContain) {
				t.Errorf("Post() body should contain %v, got: %v", tt.shouldContain, w.Body.String())
			}
		})
	}
}

func TestHandler_Post_RepositoryError(t *testing.T) {
	l := logger.NewDevelopment()
	testTemplates := map[string]string{
		"base.html": `<!DOCTYPE html><html><head><title>{{.Title}}</title></head><body>{{template "content" .}}</body></html>`,
		"post.html": `{{define "content"}}<h1>{{.Data.Post.Title}}</h1>{{end}}`,
	}
	renderer := template.NewTestRenderer(testTemplates)
	
	// Create a mock that returns an error
	mockRepo := &ErrorPostRepository{}
	
	h := New(l, renderer, mockRepo)
	req := httptest.NewRequest("GET", "/posts/test-post", nil)
	w := httptest.NewRecorder()

	h.Post(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Post() with repository error should return %v, got %v", http.StatusInternalServerError, w.Code)
	}
}

// ErrorPostRepository for testing error scenarios
type ErrorPostRepository struct{}

func (e *ErrorPostRepository) GetAll() ([]*post.Post, error) {
	return nil, fmt.Errorf("repository error")
}

func (e *ErrorPostRepository) GetByID(id string) (*post.Post, error) {
	return nil, fmt.Errorf("repository error")
}

func (e *ErrorPostRepository) GetPublished() ([]*post.Post, error) {
	return nil, fmt.Errorf("repository error")
}

func (e *ErrorPostRepository) GetByTags(tags []string) ([]*post.Post, error) {
	return nil, fmt.Errorf("repository error")
}

func TestHandler_EmptyRepository(t *testing.T) {
	tests := []struct {
		name     string
		handler  func(*Handler, http.ResponseWriter, *http.Request)
		path     string
		expected string
	}{
		{
			name:     "Home with empty repository",
			handler:  (*Handler).Home,
			path:     "/",
			expected: "No posts available yet",
		},
		{
			name:     "Posts with empty repository", 
			handler:  (*Handler).Posts,
			path:     "/posts",
			expected: "No posts found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := logger.NewDevelopment()
			testTemplates := map[string]string{
				"base.html": `<!DOCTYPE html><html><head><title>{{.Title}}</title></head><body>{{template "content" .}}</body></html>`,
				"home.html": `{{define "content"}}
					<h1>Welcome to ZZave Blog</h1>
					{{if .Data.Posts}}
					<div>Posts found</div>
					{{else}}
					<div>No posts available yet</div>
					{{end}}
				{{end}}`,
				"posts.html": `{{define "content"}}
					<h1>Posts</h1>
					{{if .Data.Posts}}
					<div>{{len .Data.Posts}} posts</div>
					{{else}}
					<div>No posts found</div>
					{{end}}
				{{end}}`,
			}
			renderer := template.NewTestRenderer(testTemplates)
			
			// Empty repository - no posts
			emptyRepo := &MockPostRepository{posts: []*post.Post{}}
			
			h := New(l, renderer, emptyRepo)
			req := httptest.NewRequest("GET", tt.path, nil)
			w := httptest.NewRecorder()

			tt.handler(h, w, req)

			if w.Code != http.StatusOK {
				t.Errorf("%s status = %v, want %v", tt.name, w.Code, http.StatusOK)
			}

			if !strings.Contains(w.Body.String(), tt.expected) {
				t.Errorf("%s should contain %q, got: %s", tt.name, tt.expected, w.Body.String())
			}
		})
	}
}
