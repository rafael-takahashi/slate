package config

import (
	"fmt"
	"os"
)

type Config struct {
	SocketPath  string
	DatabaseURL string
}

func Load() (*Config, error) {
	c := &Config{
		SocketPath:  os.Getenv("SOCKET_PATH"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	if c.SocketPath == "" {
		return nil, fmt.Errorf("SOCKET_PATH is required")
	}
	if c.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	return c, nil
}
