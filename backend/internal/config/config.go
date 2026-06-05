package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	// SocketPath is the Unix domain socket the server listens on. The backend
	// has no TCP listener: nginx reaches it over this socket, and the socket's
	// filesystem permissions are the trust boundary. CORS and an IP allow-list
	// are intentionally absent — the frontend is same-origin and the only
	// client of this socket is the reverse proxy.
	SocketPath  string
	DatabaseURL string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	c := &Config{
		SocketPath:  getenv("SOCKET_PATH", "/tmp/slate.sock"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	if c.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	return c, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
