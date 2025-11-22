// ABOUTME: HTTP handlers for blog endpoints
// ABOUTME: Clean separation of HTTP concerns from business logic

package handler

import (
	"fmt"
	"net/http"

	"github.com/vezzalinistefano/blog/internal/logger"
	"github.com/vezzalinistefano/blog/internal/post"
	"github.com/vezzalinistefano/blog/internal/template"
)

// TemplateRenderer defines the interface for rendering templates
type TemplateRenderer interface {
	Render(w http.ResponseWriter, templateName string, data template.PageData) error
}

type Handler struct {
	logger   logger.Logger
	renderer TemplateRenderer
	postRepo post.Repository
}

func New(l logger.Logger, renderer TemplateRenderer, postRepo post.Repository) *Handler {
	return &Handler{
		logger:   l,
		renderer: renderer,
		postRepo: postRepo,
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	h.logger.Debug("health check requested", "method", r.Method, "path", r.URL.Path)
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, `{"status":"ok"}`)
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.logger.Warn("page not found", "method", r.Method, "path", r.URL.Path)
		http.NotFound(w, r)
		return
	}
	
	h.logger.Info("home page requested", "method", r.Method, "user_agent", r.Header.Get("User-Agent"))

	w.Header().Set("Content-Type", "text/html")
	
	// Get recent posts for the home page (limit to 3)
	allPosts, err := h.postRepo.GetPublished()
	if err != nil {
		h.logger.Warn("failed to retrieve posts for home page", "error", err)
		allPosts = []*post.Post{} // Continue with empty list
	}
	
	// Limit to 3 most recent posts
	recentPosts := allPosts
	if len(allPosts) > 3 {
		recentPosts = allPosts[:3]
	}
	
	homeData := struct {
		Posts []*post.Post
	}{
		Posts: recentPosts,
	}
	
	data := template.PageData{
		Title:       "ZZave Blog",
		Description: "A modern blog about Go, web development, and software engineering",
		Data:        homeData,
	}
	
	if err := h.renderer.Render(w, "home", data); err != nil {
		h.logger.Error("failed to render home template", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) Posts(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("posts page requested", "method", r.Method, "user_agent", r.Header.Get("User-Agent"))

	w.Header().Set("Content-Type", "text/html")
	
	// Parse query parameters for filtering
	query := r.URL.Query()
	tagFilter := query.Get("tag")
	
	var posts []*post.Post
	var err error
	
	if tagFilter != "" {
		// Filter by tag
		posts, err = h.postRepo.GetByTags([]string{tagFilter})
		h.logger.Debug("filtering posts by tag", "tag", tagFilter)
	} else {
		// Get all published posts
		posts, err = h.postRepo.GetPublished()
	}
	
	if err != nil {
		h.logger.Error("failed to retrieve posts", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	
	// Collect all unique tags for the filter dropdown
	allTags := h.collectAllTags()
	
	// Create template data
	postsData := struct {
		Posts []*post.Post
		Tags  []string
	}{
		Posts: posts,
		Tags:  allTags,
	}
	
	data := template.PageData{
		Title:       "All Posts - ZZave Blog",
		Description: "Discover articles about Go, web development, and software engineering",
		Data:        postsData,
	}
	
	if err := h.renderer.Render(w, "posts", data); err != nil {
		h.logger.Error("failed to render posts template", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

// collectAllTags returns all unique tags from published posts
func (h *Handler) collectAllTags() []string {
	posts, err := h.postRepo.GetPublished()
	if err != nil {
		h.logger.Warn("failed to collect tags", "error", err)
		return []string{}
	}
	
	tagSet := make(map[string]bool)
	for _, post := range posts {
		for _, tag := range post.Tags {
			tagSet[tag] = true
		}
	}
	
	var tags []string
	for tag := range tagSet {
		tags = append(tags, tag)
	}
	
	return tags
}
