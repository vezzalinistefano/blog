// ABOUTME: HTTP server setup and routing configuration
// ABOUTME: Provides clean interface for starting the web server

package server

import (
	"fmt"
	"net/http"

	"github.com/vezzalinistefano/blog/internal/config"
	"github.com/vezzalinistefano/blog/internal/handler"
	"github.com/vezzalinistefano/blog/internal/logger"
)

type Server struct {
	config  *config.Config
	handler *handler.Handler
	logger  logger.Logger
}

func New(cfg *config.Config, h *handler.Handler, l logger.Logger) *Server {
	return &Server{
		config:  cfg,
		handler: h,
		logger:  l,
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	// Register routes
	mux.HandleFunc("/health", s.handler.Health)
	mux.HandleFunc("/", s.handler.Home)

	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	s.logger.Info("server listening", "address", addr)
	
	return http.ListenAndServe(addr, mux)
}
