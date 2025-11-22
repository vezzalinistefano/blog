// ABOUTME: Main entry point for the blog application - dependency injection only
// ABOUTME: Wires up configuration, handlers, and server without business logic

package main

import (
	"log"

	"github.com/vezzalinistefano/blog/internal/config"
	"github.com/vezzalinistefano/blog/internal/handler"
	"github.com/vezzalinistefano/blog/internal/logger"
	"github.com/vezzalinistefano/blog/internal/post"
	"github.com/vezzalinistefano/blog/internal/server"
	"github.com/vezzalinistefano/blog/internal/template"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}
	
	// Initialize logger
	loggerConfig := logger.Config{
		Level:       cfg.LogLevel,
		Environment: cfg.Environment,
	}
	l, err := logger.FromConfig(loggerConfig)
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	
	// Initialize template renderer
	renderer, err := template.New("web/templates", l)
	if err != nil {
		log.Fatalf("failed to initialize template renderer: %v", err)
	}
	
	// Initialize post repository
	postRepo := post.NewFileRepository(cfg.StoragePath, l)
	
	// Initialize dependencies
	h := handler.New(l, renderer, postRepo)
	s := server.New(cfg, h, l)
	
	// Start server
	l.Info("starting server", "host", cfg.Host, "port", cfg.Port)
	if err := s.Start(); err != nil {
		l.Error("server failed", "error", err)
		log.Fatalf("server failed: %v", err)
	}
}
