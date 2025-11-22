// ABOUTME: Main entry point for the blog application - dependency injection only
// ABOUTME: Wires up configuration, handlers, and server without business logic

package main

import (
	"log"

	"github.com/vezzalinistefano/blog/internal/config"
	"github.com/vezzalinistefano/blog/internal/handler"
	"github.com/vezzalinistefano/blog/internal/logger"
	"github.com/vezzalinistefano/blog/internal/server"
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
	
	// Initialize dependencies
	h := handler.New(l)
	s := server.New(cfg, h, l)
	
	// Start server
	l.Info("starting server", "host", cfg.Host, "port", cfg.Port)
	if err := s.Start(); err != nil {
		l.Error("server failed", "error", err)
		log.Fatalf("server failed: %v", err)
	}
}
