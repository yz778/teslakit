package main

import (
	"os"
	"testing"
)

func TestGetEnvAsInt(t *testing.T) {
	tests := []struct {
		name         string
		envKey       string
		envValue     string
		defaultValue int
		expected     int
	}{
		{"Valid integer", "TEST_INT", "42", 10, 42},
		{"Invalid integer", "TEST_INT", "invalid", 10, 10},
		{"Empty value", "TEST_INT", "", 10, 10},
		{"Unset env var", "UNSET_VAR", "", 10, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.envKey, tt.envValue)
				defer os.Unsetenv(tt.envKey)
			}

			result := getEnvAsInt(tt.envKey, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("Expected %d, got %d", tt.expected, result)
			}
		})
	}
}

func TestGetEnvAsFloat(t *testing.T) {
	tests := []struct {
		name         string
		envKey       string
		envValue     string
		defaultValue float64
		expected     float64
	}{
		{"Valid float", "TEST_FLOAT", "3.14", 1.0, 3.14},
		{"Invalid float", "TEST_FLOAT", "invalid", 1.0, 1.0},
		{"Empty value", "TEST_FLOAT", "", 1.0, 1.0},
		{"Unset env var", "UNSET_VAR", "", 1.0, 1.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.envKey, tt.envValue)
				defer os.Unsetenv(tt.envKey)
			}

			result := getEnvAsFloat(tt.envKey, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("Expected %f, got %f", tt.expected, result)
			}
		})
	}
}
