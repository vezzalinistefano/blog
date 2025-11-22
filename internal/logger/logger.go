// ABOUTME: Logger interface and zap implementation for structured logging
// ABOUTME: Provides dependency-injectable logging with configuration support

package logger

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger defines the interface for structured logging
type Logger interface {
	Info(msg string, keysAndValues ...interface{})
	Error(msg string, keysAndValues ...interface{})
	Debug(msg string, keysAndValues ...interface{})
	Warn(msg string, keysAndValues ...interface{})
	With(keysAndValues ...interface{}) Logger
}

// ZapLogger implements Logger using zap
type ZapLogger struct {
	logger *zap.Logger
}

// NewZap creates a new ZapLogger
func NewZap(logger *zap.Logger) Logger {
	return &ZapLogger{logger: logger}
}

func (l *ZapLogger) Info(msg string, keysAndValues ...interface{}) {
	l.logger.Sugar().Infow(msg, keysAndValues...)
}

func (l *ZapLogger) Error(msg string, keysAndValues ...interface{}) {
	l.logger.Sugar().Errorw(msg, keysAndValues...)
}

func (l *ZapLogger) Debug(msg string, keysAndValues ...interface{}) {
	l.logger.Sugar().Debugw(msg, keysAndValues...)
}

func (l *ZapLogger) Warn(msg string, keysAndValues ...interface{}) {
	l.logger.Sugar().Warnw(msg, keysAndValues...)
}

func (l *ZapLogger) With(keysAndValues ...interface{}) Logger {
	return &ZapLogger{
		logger: l.logger.Sugar().With(keysAndValues...).Desugar(),
	}
}

// Config holds logger configuration
type Config struct {
	Level       string
	Environment string
}

// NewProduction creates a production logger
func NewProduction() Logger {
	logger, _ := zap.NewProduction()
	return NewZap(logger)
}

// NewDevelopment creates a development logger
func NewDevelopment() Logger {
	logger, _ := zap.NewDevelopment()
	return NewZap(logger)
}

// FromConfig creates a logger from configuration
func FromConfig(config Config) (Logger, error) {
	var zapConfig zap.Config

	switch config.Environment {
	case "production":
		zapConfig = zap.NewProductionConfig()
	case "development":
		zapConfig = zap.NewDevelopmentConfig()
	default:
		zapConfig = zap.NewProductionConfig()
	}

	level, err := zapcore.ParseLevel(config.Level)
	if err != nil {
		return nil, fmt.Errorf("invalid log level %q: %w", config.Level, err)
	}
	zapConfig.Level = zap.NewAtomicLevelAt(level)

	logger, err := zapConfig.Build()
	if err != nil {
		return nil, fmt.Errorf("failed to build logger: %w", err)
	}

	return NewZap(logger), nil
}