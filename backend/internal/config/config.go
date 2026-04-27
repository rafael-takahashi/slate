package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr      string
	DatabaseURL   string
	AdminToken    string
	PoWDifficulty int
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	c := &Config{
		HTTPAddr:    getenv("HTTP_ADDR", ":8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		AdminToken:  os.Getenv("ADMIN_TOKEN"),
	}
	if c.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if c.AdminToken == "" {
		return nil, fmt.Errorf("ADMIN_TOKEN is required")
	}
	d, err := strconv.Atoi(getenv("POW_DIFFICULTY", "18"))
	if err != nil {
		return nil, fmt.Errorf("POW_DIFFICULTY: %w", err)
	}
	c.PoWDifficulty = d
	return c, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
