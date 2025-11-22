// ABOUTME: Tests for logger interface and zap implementation
// ABOUTME: Ensures proper structured logging functionality

package logger

import (
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestZapLogger_Info(t *testing.T) {
	core, logs := observer.New(zapcore.InfoLevel)
	zapLogger := zap.New(core)
	logger := NewZap(zapLogger)

	logger.Info("test message", "key", "value")

	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.Level != zapcore.InfoLevel {
		t.Errorf("expected Info level, got %v", entry.Level)
	}
	if entry.Message != "test message" {
		t.Errorf("expected message 'test message', got '%s'", entry.Message)
	}
	if entry.Context[0].Key != "key" || entry.Context[0].String != "value" {
		t.Errorf("expected context key=value, got %v", entry.Context)
	}
}

func TestZapLogger_Error(t *testing.T) {
	core, logs := observer.New(zapcore.ErrorLevel)
	zapLogger := zap.New(core)
	logger := NewZap(zapLogger)

	logger.Error("error message", "error", "something failed")

	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.Level != zapcore.ErrorLevel {
		t.Errorf("expected Error level, got %v", entry.Level)
	}
	if entry.Message != "error message" {
		t.Errorf("expected message 'error message', got '%s'", entry.Message)
	}
}

func TestZapLogger_With(t *testing.T) {
	core, logs := observer.New(zapcore.InfoLevel)
	zapLogger := zap.New(core)
	logger := NewZap(zapLogger)

	contextLogger := logger.With("service", "blog")
	contextLogger.Info("test message")

	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.Message != "test message" {
		t.Errorf("expected message 'test message', got '%s'", entry.Message)
	}

	found := false
	for _, field := range entry.Context {
		if field.Key == "service" && field.String == "blog" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected context field service=blog not found")
	}
}

func TestNewProduction(t *testing.T) {
	logger := NewProduction()
	if logger == nil {
		t.Error("NewProduction() returned nil")
	}
}

func TestNewDevelopment(t *testing.T) {
	logger := NewDevelopment()
	if logger == nil {
		t.Error("NewDevelopment() returned nil")
	}
}

func TestFromConfig(t *testing.T) {
	tests := []struct {
		name     string
		level    string
		env      string
		wantErr  bool
	}{
		{
			name:    "production config",
			level:   "info",
			env:     "production",
			wantErr: false,
		},
		{
			name:    "development config",
			level:   "debug",
			env:     "development",
			wantErr: false,
		},
		{
			name:    "invalid level",
			level:   "invalid",
			env:     "production",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := Config{
				Level:       tt.level,
				Environment: tt.env,
			}

			logger, err := FromConfig(config)
			if (err != nil) != tt.wantErr {
				t.Errorf("FromConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && logger == nil {
				t.Error("FromConfig() returned nil logger without error")
			}
		})
	}
}