package config

import (
	"strings"
	"testing"
)

func TestLoad_MissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SOCKET_PATH", "")

	cfg, err := Load()
	if err == nil {
		t.Fatalf("want error, got cfg=%+v", cfg)
	}
	if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("SOCKET_PATH", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if cfg.SocketPath != "/tmp/slate.sock" {
		t.Fatalf("SocketPath = %q", cfg.SocketPath)
	}
	if cfg.DatabaseURL != "postgres://x" {
		t.Fatalf("DatabaseURL = %q", cfg.DatabaseURL)
	}
}

func TestLoad_Overrides(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("SOCKET_PATH", "/run/slate/slate.sock")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if cfg.SocketPath != "/run/slate/slate.sock" {
		t.Fatalf("SocketPath = %q", cfg.SocketPath)
	}
}
