package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rafael-takahashi/slate/backend/internal/config"
	"github.com/rafael-takahashi/slate/backend/internal/db"
	"github.com/rafael-takahashi/slate/backend/internal/report"
	"github.com/rafael-takahashi/slate/backend/internal/slate"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config", "err", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("db.connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		logger.Error("db.migrate", "err", err)
		os.Exit(1)
	}

	slateH := &slate.Handler{Store: slate.NewPostgresRepo(pool)}
	reportH := &report.Handler{Store: report.NewPostgresRepo(pool)}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /slate/{path...}", slateH.Get)
	mux.HandleFunc("POST /slate/{path...}", slateH.Post)
	mux.HandleFunc("POST /report", reportH.Post)

	// nginx owns TLS, the same-origin frontend, edge rate limiting, access
	// logging, and security headers, and reaches this server over a Unix socket
	// (the socket's permissions are the trust boundary; the client IP comes from
	// the X-Forwarded-For header nginx sets). The only middleware the app needs
	// is panic recovery.
	handler := recoverer(logger)(mux)

	// Listen on a Unix domain socket (no TCP). Remove any stale socket left by a
	// previous crash, then restrict it to the owner+group so only nginx (in the
	// same group) can connect.
	_ = os.Remove(cfg.SocketPath)
	ln, err := net.Listen("unix", cfg.SocketPath)
	if err != nil {
		logger.Error("listen", "err", err, "socket", cfg.SocketPath)
		os.Exit(1)
	}
	if err := os.Chmod(cfg.SocketPath, 0o660); err != nil {
		logger.Error("chmod socket", "err", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("listening", "socket", cfg.SocketPath)
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("serve", "err", err)
			cancel()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown", "err", err)
	}
}
