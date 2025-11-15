package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all configuration for the application
type Config struct {
	// Email configuration
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	FromEmail    string
	ToEmail      string

	// Weather configuration
	Latitude  float64
	Longitude float64
	Location  string

	// Alert configuration
	RainThreshold float64 // Percentage (0-100)
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{}

	// Email configuration
	cfg.SMTPHost = getEnv("SMTP_HOST", "smtp.gmail.com")
	cfg.SMTPPort = getEnvInt("SMTP_PORT", 587)
	cfg.SMTPUsername = getEnvRequired("SMTP_USERNAME")
	cfg.SMTPPassword = getEnvRequired("SMTP_PASSWORD")
	cfg.FromEmail = getEnvRequired("FROM_EMAIL")
	cfg.ToEmail = getEnvRequired("TO_EMAIL")

	// Weather configuration - Caxias do Sul, Brazil coordinates
	cfg.Latitude = getEnvFloat("LATITUDE", -29.1681)
	cfg.Longitude = getEnvFloat("LONGITUDE", -51.1794)
	cfg.Location = getEnv("LOCATION", "Caxias do Sul, Brazil")

	// Alert configuration
	cfg.RainThreshold = getEnvFloat("RAIN_THRESHOLD", 30.0)

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvRequired(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("required environment variable %s is not set", key))
	}
	return value
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}

