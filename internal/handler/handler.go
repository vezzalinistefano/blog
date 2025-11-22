// ABOUTME: HTTP handlers for blog endpoints
// ABOUTME: Clean separation of HTTP concerns from business logic

package handler

import (
	"fmt"
	"net/http"

	"github.com/vezzalinistefano/blog/internal/logger"
	"github.com/vezzalinistefano/blog/internal/template"
)

// TemplateRenderer defines the interface for rendering templates
type TemplateRenderer interface {
	Render(w http.ResponseWriter, templateName string, data template.PageData) error
}

type Handler struct {
	logger   logger.Logger
	renderer TemplateRenderer
}

func New(l logger.Logger, renderer TemplateRenderer) *Handler {
	return &Handler{
		logger:   l,
		renderer: renderer,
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
	
	data := template.PageData{
		Title:     "ZZave Blog",
		PageTitle: "ZZave Blog",
		Content:   "A modern blog powered by Go and HTMX",
	}
	
	if err := h.renderer.Render(w, "home", data); err != nil {
		h.logger.Error("failed to render home template", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
