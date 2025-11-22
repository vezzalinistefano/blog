// ABOUTME: HTTP handlers for blog endpoints
// ABOUTME: Clean separation of HTTP concerns from business logic

package handler

import (
	"fmt"
	"net/http"

	"github.com/vezzalinistefano/blog/internal/logger"
)

type Handler struct {
	logger logger.Logger
}

func New(l logger.Logger) *Handler {
	return &Handler{
		logger: l,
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
	fmt.Fprint(w, `<!DOCTYPE html>
<html>
<head>
    <title>ZZave Blog</title>
</head>
<body>
    <h1>Welcome to ZZave Blog</h1>
    <p>A blog powered by Go and HTMX</p>
</body>
</html>`)
}
