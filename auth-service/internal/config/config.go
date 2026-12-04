package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/goccy/go-yaml"
	"github.com/lpernett/godotenv"
)

// Config represents the structure of the configuration file.
type Config struct {
	App string `yaml:"app"`
}

// Settings represents the structure of the environment variables.
type Settings struct {
	Port int
	ConnStr string
}

// LoadConfig reads the configuration from a yaml file and unmarshals it into a Config struct.
func LoadConfig(filepath string) (*Config, error) {
	configFileInsight, err := os.ReadFile(filepath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("config filepath does not exist: %w", err)
		}
		return nil, fmt.Errorf("error while reading config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(configFileInsight, &cfg); err != nil {
		return nil, fmt.Errorf("error parsing config file: %w", err)
	}
	return &cfg, nil

}

// LoadSettings loads the environment variables from a .env file and returns a Settings struct.
func LoadSettings() (*Settings, error) {
	if err := godotenv.Load(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf(".env file does not exist: %w", err)
		}
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	port, err := strconv.Atoi(getEnvOrDefault("PORT", "8070"))
	if err != nil {
		return nil, fmt.Errorf("invalid PORT value: %w", err)
	}


	settings := &Settings{
		Port: port,
		ConnStr: getEnvOrDefault("DATABASE_URL", "postgres://postgres:postgrespassword@localhost:5432/vtl_pipeline?sslmode=disable"),
	}

	return settings, nil

}

// getEnvOrDefault retrieves the value of the environment variable named by the key.
// If the variable is not present, it returns the provided fallback value.
func getEnvOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
