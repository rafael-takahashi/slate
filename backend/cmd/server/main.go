package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rafael-takahashi/slate/backend/internal/config"
	"github.com/rafael-takahashi/slate/backend/internal/db"
	"github.com/rafael-takahashi/slate/backend/internal/handlers"
	"github.com/rafael-takahashi/slate/backend/internal/middleware"
	"github.com/rafael-takahashi/slate/backend/internal/pow"
	"github.com/rafael-takahashi/slate/backend/internal/ratelimit"
	"github.com/rafael-takahashi/slate/backend/internal/storage"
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

	slateRepo := storage.NewSlateRepo(pool)
	reportRepo := storage.NewReportRepo(pool)
	powSvc := pow.New(cfg.PoWDifficulty)

	writeRL := ratelimit.New(ratelimit.Spec{PerMinute: 30, Burst: 10})
	readRL := ratelimit.New(ratelimit.Spec{PerMinute: 300, Burst: 50})
	reportRL := ratelimit.New(ratelimit.Spec{PerMinute: 5, Burst: 5})

	slateH := &handlers.SlateHandler{Slates: slateRepo, PoW: powSvc, WriteRL: writeRL, ReadRL: readRL}
	reportH := &handlers.ReportHandler{Reports: reportRepo, RL: reportRL}
	powH := &handlers.PoWHandler{PoW: powSvc}
	adminH := &handlers.AdminHandler{Slates: slateRepo, Token: cfg.AdminToken}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/slate/{path...}", slateH.Get)
	mux.HandleFunc("POST /api/slate/{path...}", slateH.Post)
	mux.HandleFunc("GET /api/pow/challenge", powH.Challenge)
	mux.HandleFunc("POST /api/report", reportH.Post)
	mux.HandleFunc("POST /api/admin/takedown/{path...}", adminH.Takedown)
	mux.HandleFunc("GET /robots.txt", handlers.Robots)
	mux.HandleFunc("GET /healthz", handlers.Health)

	handler := middleware.Recover(logger, middleware.Logger(logger, mux))

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("listen", "err", err)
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
