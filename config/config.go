package config

import (
	"fmt"
	"os"
)

type Config struct {
	Addr        string
	DatabaseURL string
	// RealIPHeader names a reverse-proxy header trusted to carry the real
	// client address (e.g. "X-Real-IP" behind nginx). Empty means clients
	// connect directly and the peer address is used. Set it only when the
	// backend is unreachable except through the proxy.
	RealIPHeader string
}

func Load() (*Config, error) {
	c := &Config{
		Addr:         os.Getenv("ADDR"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		RealIPHeader: os.Getenv("REAL_IP_HEADER"),
	}
	if c.Addr == "" {
		c.Addr = "127.0.0.1:8080"
	}
	if c.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	return c, nil
}
