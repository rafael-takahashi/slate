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

	"github.com/rafael-takahashi/slate/backend/config"
	"github.com/rafael-takahashi/slate/backend/db"
	"github.com/rafael-takahashi/slate/backend/middleware"
	"github.com/rafael-takahashi/slate/backend/report"
	"github.com/rafael-takahashi/slate/backend/slate"
)

// reportRetention bounds how long reporter IPs (PII) are kept.
const reportRetention = 90 * 24 * time.Hour

// sweepReports deletes reports past the retention window, once at startup and
// then daily, until ctx is cancelled.
func sweepReports(ctx context.Context, logger *slog.Logger, repo *report.PostgresRepo) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		if n, err := repo.DeleteOlderThan(ctx, reportRetention); err != nil {
			if ctx.Err() == nil {
				logger.Error("report sweep", "err", err)
			}
		} else if n > 0 {
			logger.Info("report sweep", "deleted", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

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

	reportRepo := report.NewPostgresRepo(pool)
	slateH := &slate.Handler{Store: slate.NewPostgresRepo(pool)}
	reportH := &report.Handler{Store: reportRepo, RealIPHeader: cfg.RealIPHeader}

	go sweepReports(ctx, logger, reportRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /slate/{path...}", slateH.Get)
	mux.HandleFunc("POST /slate/{path...}", slateH.Post)
	mux.HandleFunc("POST /report", reportH.Post)

	handler := middleware.Recoverer(logger)(middleware.SecurityHeaders(mux))

	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		logger.Error("listen", "err", err, "addr", cfg.Addr)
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
		logger.Info("listening", "addr", cfg.Addr)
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
