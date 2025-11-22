// ABOUTME: Configuration management with flag and environment variable support
// ABOUTME: Validates all configuration and provides sensible defaults

package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go.uber.org/zap/zapcore"
)

type Config struct {
	Port        int
	Host        string
	StoragePath string
	CacheTTL    int // seconds
	LogLevel    string
	Environment string
}

func Load() (*Config, error) {
	c := &Config{}

	flag.IntVar(&c.Port, "port", getEnvInt("PORT", 8080), "Server port")
	flag.StringVar(&c.Host, "host", getEnvString("HOST", "localhost"), "Server host")
	flag.StringVar(&c.StoragePath, "storage-path", getEnvString("STORAGE_PATH", "./storage"), "Path for local storage")
	flag.IntVar(&c.CacheTTL, "cache-ttl", getEnvInt("CACHE_TTL", 300), "Cache TTL in seconds")
	flag.StringVar(&c.LogLevel, "log-level", getEnvString("LOG_LEVEL", "info"), "Log level (debug, info, warn, error)")
	flag.StringVar(&c.Environment, "environment", getEnvString("ENVIRONMENT", "production"), "Environment (development, production)")

	flag.Parse()

	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return c, nil
}

func (c *Config) Validate() error {
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	if c.CacheTTL < 0 {
		return fmt.Errorf("cache TTL must be non-negative")
	}
	
	// Validate log level
	level := strings.ToLower(c.LogLevel)
	if _, err := zapcore.ParseLevel(level); err != nil {
		return fmt.Errorf("invalid log level %q: %w", c.LogLevel, err)
	}
	
	// Validate environment
	env := strings.ToLower(c.Environment)
	if env != "development" && env != "production" {
		return fmt.Errorf("environment must be 'development' or 'production', got %q", c.Environment)
	}
	
	return nil
}

func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
