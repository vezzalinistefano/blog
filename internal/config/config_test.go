// ABOUTME: Tests for configuration management and validation
// ABOUTME: Ensures proper flag parsing and environment variable fallback

package config

import (
	"os"
	"testing"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: Config{
				Port:        8080,
				Host:        "localhost",
				StoragePath: "./storage",
				CacheTTL:    300,
				LogLevel:    "info",
				Environment: "production",
			},
			wantErr: false,
		},
		{
			name: "invalid port - too low",
			config: Config{
				Port:        0,
				Host:        "localhost",
				StoragePath: "./storage",
				CacheTTL:    300,
				LogLevel:    "info",
				Environment: "production",
			},
			wantErr: true,
		},
		{
			name: "invalid port - too high",
			config: Config{
				Port:        65536,
				Host:        "localhost",
				StoragePath: "./storage",
				CacheTTL:    300,
				LogLevel:    "info",
				Environment: "production",
			},
			wantErr: true,
		},
		{
			name: "invalid cache TTL",
			config: Config{
				Port:        8080,
				Host:        "localhost",
				StoragePath: "./storage",
				CacheTTL:    -1,
				LogLevel:    "info",
				Environment: "production",
			},
			wantErr: true,
		},
		{
			name: "invalid log level",
			config: Config{
				Port:        8080,
				Host:        "localhost",
				StoragePath: "./storage",
				CacheTTL:    300,
				LogLevel:    "invalid",
				Environment: "production",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetEnvString(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		want         string
	}{
		{
			name:         "returns env value when set",
			key:          "TEST_KEY",
			defaultValue: "default",
			envValue:     "env_value",
			want:         "env_value",
		},
		{
			name:         "returns default when env not set",
			key:          "TEST_KEY_UNSET",
			defaultValue: "default",
			envValue:     "",
			want:         "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}

			got := getEnvString(tt.key, tt.defaultValue)
			if got != tt.want {
				t.Errorf("getEnvString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetEnvInt(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue int
		envValue     string
		want         int
	}{
		{
			name:         "returns env value when set and valid",
			key:          "TEST_INT_KEY",
			defaultValue: 123,
			envValue:     "456",
			want:         456,
		},
		{
			name:         "returns default when env not set",
			key:          "TEST_INT_KEY_UNSET",
			defaultValue: 123,
			envValue:     "",
			want:         123,
		},
		{
			name:         "returns default when env value invalid",
			key:          "TEST_INT_KEY_INVALID",
			defaultValue: 123,
			envValue:     "invalid",
			want:         123,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}

			got := getEnvInt(tt.key, tt.defaultValue)
			if got != tt.want {
				t.Errorf("getEnvInt() = %v, want %v", got, tt.want)
			}
		})
	}
}
