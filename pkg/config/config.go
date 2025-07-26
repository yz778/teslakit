package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"teslakit/pkg/types"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"gopkg.in/yaml.v2"
)

// LoadGeofences loads geofences from a YAML file.
func LoadGeofences(filename string) ([]types.Geofence, error) {
	file, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read geofence file: %w", err)
	}
	var geofences []types.Geofence
	err = yaml.Unmarshal(file, &geofences)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal geofence file: %w", err)
	}
	return geofences, nil
}

// LoadConfig loads configuration from environment variables using envconfig.
// It first attempts to load from a .env file, then processes environment variables.
func LoadConfig() (*types.Config, error) {
	// Load .env file if it exists (ignore errors if file doesn't exist)
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found or error loading it: %v", err)
	}

	var config types.Config

	// Process environment variables into the config struct
	if err := envconfig.Process("", &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// LoadConfigWithFallback loads configuration using envconfig with fallback to manual parsing.
// This ensures backward compatibility with existing deployments.
func LoadConfigWithFallback() *types.Config {
	// Try the new envconfig approach first
	if config, err := LoadConfig(); err == nil {
		log.Println("Configuration loaded successfully using envconfig")
		return config
	} else {
		log.Printf("Failed to load config with envconfig: %v", err)
		log.Println("Falling back to manual environment variable parsing")
		return loadConfigManual()
	}
}

// loadConfigManual provides the original manual configuration loading as fallback
func loadConfigManual() *types.Config {
	config := &types.Config{}

	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found or error loading it: %v", err)
	}

	// MQTT Configuration
	config.MQTT.BrokerURL = getEnvAsString("MQTT_BROKER_URL", "tcp://localhost:1883")
	config.MQTT.ClientID = getEnvAsString("MQTT_CLIENT_ID", "teslakit")
	config.MQTT.Topic = getEnvAsString("MQTT_TOPIC", "teslamate/cars/1")
	config.MQTT.Username = getEnvAsString("MQTT_USERNAME", "")
	config.MQTT.Password = getEnvAsString("MQTT_PASSWORD", "")

	// Slack Configuration
	config.Slack.BotToken = getEnvAsString("SLACK_BOT_TOKEN", "")
	config.Slack.AppToken = getEnvAsString("SLACK_APP_TOKEN", "")
	config.Slack.AlertChannel = getEnvAsString("SLACK_ALERT_CHANNEL", "")
	config.Slack.Debug = getEnvAsBool("SLACK_DEBUG", false)

	// Email Configuration
	config.Email.SMTPHost = getEnvAsString("EMAIL_SMTP_HOST", "")
	config.Email.SMTPPort = getEnvAsInt("EMAIL_SMTP_PORT", 587)
	config.Email.SMTPUsername = getEnvAsString("EMAIL_SMTP_USERNAME", "")
	config.Email.SMTPPassword = getEnvAsString("EMAIL_SMTP_PASSWORD", "")
	config.Email.From = getEnvAsString("EMAIL_FROM", "")
	config.Email.To = getEnvAsString("EMAIL_TO", "")

	// Geoapify Configuration
	config.Geoapify.APIKey = getEnvAsString("GEOAPIFY_API_KEY", "")

	// Postgres Configuration
	config.Postgres.Host = getEnvAsString("POSTGRES_HOST", "localhost")
	config.Postgres.Port = getEnvAsInt("POSTGRES_PORT", 5432)
	config.Postgres.User = getEnvAsString("POSTGRES_USER", "postgres")
	config.Postgres.Password = getEnvAsString("POSTGRES_PASSWORD", "")
	config.Postgres.DBName = getEnvAsString("POSTGRES_DB", "teslamate")

	// Alert Configuration
	config.Alerts.Range.ThresholdKm = getEnvAsInt("ALERTS_RANGE_THRESHOLD_KM", 100)
	config.Alerts.Range.Increment = getEnvAsInt("ALERTS_RANGE_INCREMENT", 10)
	config.Alerts.InteriorTemp.ThresholdC = getEnvAsInt("ALERTS_INTERIOR_TEMP_THRESHOLD_C", 35)
	config.Alerts.InteriorTemp.Increment = getEnvAsInt("ALERTS_INTERIOR_TEMP_INCREMENT", 5)
	config.Alerts.TPMS.LowPressureBar = getEnvAsFloat64("ALERTS_TPMS_LOW_PRESSURE_BAR", 2.0)
	config.Alerts.TPMS.DeviationBar = getEnvAsFloat64("ALERTS_TPMS_DEVIATION_BAR", 0.3)

	return config
}

// Helper functions for manual config loading (backward compatibility)
func getEnvAsBool(key string, defaultValue bool) bool {
	if valueStr := os.Getenv(key); valueStr != "" {
		if value, err := strconv.ParseBool(valueStr); err == nil {
			return value
		}
	}
	return defaultValue
}

func getEnvAsString(key string, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if valueStr := os.Getenv(key); valueStr != "" {
		if value, err := strconv.Atoi(valueStr); err == nil {
			return value
		}
	}
	return defaultValue
}

func getEnvAsFloat64(key string, defaultValue float64) float64 {
	if valueStr := os.Getenv(key); valueStr != "" {
		if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
			return value
		}
	}
	return defaultValue
}
