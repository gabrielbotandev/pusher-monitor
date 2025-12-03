package config

import (
	"fmt"
	"os"
	"strconv"

	"pusher-monitor/internal/version"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the Pusher Monitor client
type Config struct {
	Host   string
	Port   int
	Key    string
	Secret string
	AppID  string
	SSL    bool
}

// Load reads the configuration from environment variables
// It first tries to load from .env file if it exists
func Load() (*Config, error) {
	// Try to load .env file (ignore error if it doesn't exist)
	_ = godotenv.Load()

	host := os.Getenv("PUSHER_HOST")
	if host == "" {
		return nil, fmt.Errorf("PUSHER_HOST is required")
	}

	portStr := os.Getenv("PUSHER_PORT")
	if portStr == "" {
		return nil, fmt.Errorf("PUSHER_PORT is required")
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("PUSHER_PORT must be a valid number: %w", err)
	}

	key := os.Getenv("PUSHER_KEY")
	if key == "" {
		return nil, fmt.Errorf("PUSHER_KEY is required")
	}

	secret := os.Getenv("PUSHER_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("PUSHER_SECRET is required")
	}

	appID := os.Getenv("PUSHER_APP_ID")
	if appID == "" {
		return nil, fmt.Errorf("PUSHER_APP_ID is required")
	}

	sslStr := os.Getenv("PUSHER_SSL")
	ssl := true // default to true (secure)
	if sslStr != "" {
		ssl, err = strconv.ParseBool(sslStr)
		if err != nil {
			return nil, fmt.Errorf("PUSHER_SSL must be true or false: %w", err)
		}
	}

	return &Config{
		Host:   host,
		Port:   port,
		Key:    key,
		Secret: secret,
		AppID:  appID,
		SSL:    ssl,
	}, nil
}

// WebSocketURL returns the full WebSocket URL for the Pusher connection
func (c *Config) WebSocketURL() string {
	scheme := "ws"
	if c.SSL {
		scheme = "wss"
	}
	return fmt.Sprintf("%s://%s:%d/app/%s?protocol=7&client=pusher-monitor&version=%s",
		scheme, c.Host, c.Port, c.Key, version.Version)
}

