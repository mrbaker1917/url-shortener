package config

import (
	"fmt"
	"os"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	Port        string
	DatabaseURL string
	BaseURL     string // e.g. http://localhost:8080 — used to build short_url in responses
}

// Load reads configuration from the environment.
// TODO: implement loading PORT, DATABASE_URL, and BASE_URL (default BASE_URL to http://localhost:{PORT}).
func Load() (*Config, error) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = fmt.Sprintf("http://localhost:%s", port)
	}

	return &Config{
		Port:        port,
		DatabaseURL: dbURL,
		BaseURL:     baseURL,
	}, nil
}
